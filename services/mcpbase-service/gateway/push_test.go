package gateway

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type pushFixture struct {
	audit  *MemoryAuditRecorder
	dr     *DashboardRouter
	push   *PushService
	store  *embassydb.Push
	server *httptest.Server
	hits   atomic.Int32
	status atomic.Int32
	roles  map[string][]Role
}

func newPushFixture(t *testing.T) *pushFixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+strings.ReplaceAll(t.Name(), "/", "_")+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := embassydb.Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	f := &pushFixture{audit: NewMemoryAuditRecorder(), store: embassydb.NewPush(db), roles: map[string][]Role{}}
	f.status.Store(http.StatusCreated)
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		f.hits.Add(1)
		w.WriteHeader(int(f.status.Load()))
	}))
	t.Cleanup(f.server.Close)
	priv, pub, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	f.push = NewPushService(PushConfig{Store: f.store, Keys: PushKeys{Public: pub, Private: priv},
		Subject: "mailto:test@example.com", DevHost: func(h string) bool { return h == "127.0.0.1" }})
	f.dr = NewDashboardRouter(RouterConfig{Audit: f.audit, NotificationRead: embassydb.NewNotificationReads(db), Push: f.push})
	f.push.roles = func(_ context.Context, w string) ([]Role, error) { return f.roles[w], nil }
	return f
}

func (f *pushFixture) call(t *testing.T, wallet, method, path, body string, want int) map[string]any {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req = req.WithContext(WithAuthClaims(req.Context(), &AuthClaims{Wallet: wallet, Role: string(RoleOperator)}))
	rec := httptest.NewRecorder()
	f.dr.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s = %d %s, want %d", method, path, rec.Code, rec.Body, want)
	}
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func subscriptionJSON(t *testing.T, endpoint string) string {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b64 := base64.RawURLEncoding
	raw, _ := json.Marshal(map[string]any{"endpoint": endpoint, "lang": "tr", "keys": map[string]string{
		"p256dh": b64.EncodeToString(k.PublicKey().Bytes()), "auth": b64.EncodeToString(make([]byte, 16))}})
	return string(raw)
}

func (f *pushFixture) dead(actor string) {
	f.audit.RecordAudit(context.Background(), AuditEvent{EventType: AuditEventDeliveryDead, Actor: actor,
		PayloadRefs: map[string]string{"report_uid": "r1"}})
}

func (f *pushFixture) expect(t *testing.T, want int32, why string) {
	t.Helper()
	if err := f.push.advance(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.hits.Swap(0); got != want {
		t.Fatalf("%s: %d pushes, want %d", why, got, want)
	}
}

func TestPushSendsWhatTheBellShows(t *testing.T) {
	f := newPushFixture(t)
	ctx := context.Background()
	f.roles["0xop"] = []Role{RoleOperator}
	f.dead("outbox")
	f.call(t, "0xop", "POST", pushPath+"/subscriptions", subscriptionJSON(t, f.server.URL+"/op"), 200)

	f.expect(t, 0, "history before the first start")
	f.dead("outbox")
	f.expect(t, 1, "new event")
	f.expect(t, 0, "same event again")

	// A new service on the same store is a restart.
	again := NewPushService(f.push.cfg)
	again.bind(f.dr.notifications, nil)
	again.roles = f.push.roles
	f.push = again
	f.expect(t, 0, "after a restart")

	f.dead("0xOP")
	f.expect(t, 0, "the wallet's own action")
	f.audit.RecordAudit(ctx, AuditEvent{EventType: AuditEventReportPending, Actor: "system"})
	f.expect(t, 0, "officer-only event")
	f.roles["0xop"] = nil
	f.dead("outbox")
	f.expect(t, 0, "revoked role")
}

func TestPushRetriesAndForgets(t *testing.T) {
	f := newPushFixture(t)
	ctx := context.Background()
	f.roles["0xop"] = []Role{RoleOperator}
	endpoint := f.server.URL + "/op"
	f.expect(t, 0, "first start")
	f.call(t, "0xop", "POST", pushPath+"/subscriptions", subscriptionJSON(t, endpoint), 200)

	f.status.Store(503)
	f.dead("outbox")
	f.expect(t, 1, "first try")
	f.status.Store(201)
	f.push.retry(ctx)
	f.expect(t, 1, "retry")
	f.push.retry(ctx)
	f.expect(t, 0, "nothing left to retry")

	// Cleared in the panel while it waited for a retry.
	f.status.Store(503)
	f.dead("outbox")
	f.expect(t, 1, "second event")
	f.call(t, "0xop", "DELETE", "/api/v1/notifications/2", "", 200)
	f.push.retry(ctx)
	f.expect(t, 0, "cleared notification")

	f.status.Store(410)
	f.dead("outbox")
	f.expect(t, 1, "expired subscription")
	if ok, _ := f.store.Has(ctx, "0xop", endpoint); ok {
		t.Fatal("expired subscription was kept")
	}
}

func TestPushSubscriptionRoutes(t *testing.T) {
	f := newPushFixture(t)
	if out := f.call(t, "0xop", "GET", pushPath, "", 200); out["enabled"] != true || out["public_key"] != f.push.cfg.Keys.Public {
		t.Fatalf("key = %v", out)
	}
	for _, bad := range []string{"", "{}", `{"endpoint":"https://8.8.8.8/x"}`,
		subscriptionJSON(t, "https://10.0.0.1/x"), subscriptionJSON(t, "http://8.8.8.8/x")} {
		f.call(t, "0xop", "POST", pushPath+"/subscriptions", bad, 400)
	}
	endpoint := f.server.URL + "/op"
	sub := subscriptionJSON(t, endpoint)
	f.call(t, "0xop", "POST", pushPath+"/subscriptions", sub, 200)
	f.call(t, "0xother", "DELETE", pushPath+"/subscriptions", sub, 200)
	if out := f.call(t, "0xop", "POST", pushPath+"/subscriptions/status", sub, 200); out["subscribed"] != true {
		t.Fatal("another wallet removed the subscription")
	}
	f.call(t, "0xop", "DELETE", pushPath+"/subscriptions", sub, 200)
	if out := f.call(t, "0xop", "POST", pushPath+"/subscriptions/status", sub, 200); out["subscribed"] != false {
		t.Fatal("subscription not removed")
	}

	f.dr.push = nil
	if out := f.call(t, "0xop", "GET", pushPath, "", 200); out["enabled"] != false {
		t.Fatalf("push off = %v", out)
	}
	f.call(t, "0xop", "POST", pushPath+"/subscriptions", sub, 404)
}

func TestPushTextCoversEveryNotification(t *testing.T) {
	for event, kind := range notificationKinds {
		n := NodeNotification{Event: event, Kind: kind, Refs: map[string]string{}}
		for _, lang := range []string{"en", "tr"} {
			if title, _ := pushText(n, lang); title == "" {
				t.Errorf("%s has no %s title", event, lang)
			}
		}
		if link := pushLink(n, []Role{RoleOwner}); !strings.HasPrefix(link, "/") || link == "/audit" {
			t.Errorf("%s opens %q", event, link)
		}
	}
	n := NodeNotification{Event: "REPORT_RECEIVED", Kind: "inbound_received",
		Refs: map[string]string{"status": "verified", "report_uid": "r/7", "from": "0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}
	if title, body := pushText(n, "tr"); title != "Yeni rapor doğrulandı" || body != "0xbbbb…bbbb" {
		t.Fatalf("text = %q %q", title, body)
	}
	if link := pushLink(n, nil); link != "/delivery/inbound/r%2F7" {
		t.Fatalf("link = %q", link)
	}
}
