// Browser push of a node: the subscription endpoints and the sender that
// follows the audit log.

package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/pushsub"
)

// A node pushes the same notifications the bell shows, to the browsers a
// wallet turned on. What a wallet may see is decided when the message is sent,
// so a revoked role stops its pushes at once. The push service (Google,
// Mozilla, Microsoft) gets ciphertext and the time of sending; the text holds
// ids and states, never report content.

const (
	pushPath = "/api/v1/notifications/push"
	// pushMaxAge: an older event is no longer worth a system notification.
	pushMaxAge     = 24 * time.Hour
	pushTimeout    = 10 * time.Second
	pushRetryEvery = 30 * time.Second
	pushMaxPending = 500
)

// PushKeys is the node's VAPID identity (base64url).
type PushKeys struct {
	Public  string `json:"public_key"`
	Private string `json:"private_key"`
}

// PushConfig configures PushService.
type PushConfig struct {
	Store *embassydb.Push
	Keys  PushKeys
	// Subject is the contact push services see (mailto: or https:).
	Subject string
	// DevHost names local test receivers exempt from the SSRF wall (tests).
	DevHost func(host string) bool
}

// PushService stores browser subscriptions and sends notifications to them.
// NewDashboardRouter binds it to the feed and the role resolver.
type PushService struct {
	cfg     PushConfig
	guard   *netguard.Guard
	client  *http.Client
	feed    *notificationFeed
	roles   func(ctx context.Context, wallet string) ([]Role, error)
	pending []pushJob
}

// pushJob is one event for one browser.
type pushJob struct {
	ev     AuditEvent
	sub    embassydb.PushSubscription
	logged bool // the first failure was logged
}

// NewPushService builds the service; call Run once the router exists.
func NewPushService(cfg PushConfig) *PushService {
	return &PushService{cfg: cfg, guard: netguard.New(nil), client: &http.Client{Timeout: pushTimeout}}
}

func (p *PushService) bind(feed *notificationFeed, resolver *NodeRoleResolver) {
	p.feed = feed
	p.roles = func(ctx context.Context, wallet string) ([]Role, error) {
		if resolver == nil {
			return nil, nil
		}
		res, err := resolver.Resolve(ctx, wallet)
		return res.Roles, err
	}
}

// Do implements webpush.HTTPClient: the guard re-checks the address when
// dialing and on redirects.
func (p *PushService) Do(req *http.Request) (*http.Response, error) {
	if p.cfg.DevHost != nil && p.cfg.DevHost(req.URL.Hostname()) {
		return p.client.Do(req)
	}
	return p.guard.DoResponse(p.client, req)
}

// Run sends new notifications until ctx ends. The cursor is stored, so a
// restart continues where it stopped; the first start skips the history.
func (p *PushService) Run(ctx context.Context) {
	wake, stop := p.feed.audit.Subscribe(ctx)
	defer stop()
	// The tick retries failed sends and covers an event the fan-out dropped.
	tick := time.NewTicker(pushRetryEvery)
	defer tick.Stop()
	for {
		if err := p.advance(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[push] %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case _, ok := <-wake:
			if !ok {
				return
			}
		case <-tick.C:
			p.retry(ctx)
		}
	}
}

// advance sends every event after the cursor. The cursor moves before the
// sends of an event: a crash in between costs one push, never a repeat loop.
func (p *PushService) advance(ctx context.Context) error {
	cursor, ok, err := p.cfg.Store.Cursor(ctx)
	if err != nil {
		return fmt.Errorf("read cursor: %w", err)
	}
	for {
		events := p.feed.audit.EntriesAfter(cursor)
		if len(events) == 0 {
			if !ok {
				return p.cfg.Store.SetCursor(ctx, cursor)
			}
			return nil
		}
		last := events[len(events)-1].Idx
		if !ok {
			cursor = last // first start: the history is not news
			continue
		}
		notifiable := events[:0:0]
		for _, ev := range events {
			if notificationKinds[ev.EventType] != "" {
				notifiable = append(notifiable, ev)
			}
		}
		if err := p.cfg.Store.SetCursor(ctx, last); err != nil {
			return fmt.Errorf("store cursor: %w", err)
		}
		cursor = last
		if len(notifiable) == 0 {
			continue
		}
		subs, err := p.cfg.Store.All(ctx)
		if err != nil {
			return fmt.Errorf("list subscriptions: %w", err)
		}
		for _, ev := range notifiable {
			for _, sub := range subs {
				p.try(ctx, pushJob{ev: ev, sub: sub})
			}
		}
	}
}

func (p *PushService) retry(ctx context.Context) {
	jobs := p.pending
	p.pending = nil
	for _, job := range jobs {
		// Turned off since.
		if ok, err := p.cfg.Store.Has(ctx, job.sub.Wallet, job.sub.Endpoint); err == nil && !ok {
			continue
		}
		p.try(ctx, job)
	}
}

// try sends job and keeps it for the next tick when that may still help.
func (p *PushService) try(ctx context.Context, job pushJob) {
	err := p.send(ctx, job)
	if err == nil {
		return
	}
	if len(p.pending) >= pushMaxPending {
		log.Printf("[push] event %d dropped, too many waiting: %v", job.ev.Idx, err)
		return
	}
	if !job.logged {
		log.Printf("[push] event %d not sent yet, trying again every %s: %v", job.ev.Idx, pushRetryEvery, err)
		job.logged = true
	}
	p.pending = append(p.pending, job)
}

// send returns an error only when a retry may help.
func (p *PushService) send(ctx context.Context, job pushJob) error {
	if p.feed.now().Sub(time.UnixMilli(job.ev.Timestamp)) > pushMaxAge {
		return nil
	}
	roles, err := p.roles(ctx, job.sub.Wallet)
	if err != nil {
		return err
	}
	n, ok, err := p.feed.visible(ctx, job.ev, job.sub.Wallet, roles)
	if err != nil || !ok || n.Read {
		return err
	}
	title, body := pushText(n, job.sub.Lang)
	msg, err := json.Marshal(map[string]string{
		"title": title, "body": body, "link": pushLink(n, roles),
		"tag": "notification-" + strconv.FormatInt(n.ID, 10),
	})
	if err != nil {
		return nil
	}
	resp, err := webpush.SendNotificationWithContext(ctx, msg, &webpush.Subscription{
		Endpoint: job.sub.Endpoint,
		Keys:     webpush.Keys{P256dh: job.sub.P256dh, Auth: job.sub.Auth},
	}, &webpush.Options{
		HTTPClient: p,
		// The library prefixes "mailto:" itself unless the subject is https.
		Subscriber:      strings.TrimPrefix(p.cfg.Subject, "mailto:"),
		Topic:           "n" + strconv.FormatInt(n.ID, 10),
		TTL:             int(pushMaxAge / time.Second),
		Urgency:         webpush.UrgencyHigh,
		VAPIDPublicKey:  p.cfg.Keys.Public,
		VAPIDPrivateKey: p.cfg.Keys.Private,
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	outcome := pushsub.Classify(resp.StatusCode)
	// 401/403: the browser subscribed with another key (the node's key file was
	// replaced). Dropping the row makes the panel offer to turn push on again.
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		outcome = pushsub.Gone
	}
	switch outcome {
	case pushsub.Retry:
		return fmt.Errorf("push service answered %d", resp.StatusCode)
	case pushsub.Gone:
		log.Printf("[push] a subscription is gone (%d), removed", resp.StatusCode)
		if err := p.cfg.Store.Delete(ctx, job.sub.Wallet, job.sub.Endpoint); err != nil {
			log.Printf("[push] remove subscription: %v", err)
		}
	case pushsub.Rejected:
		log.Printf("[push] event %d rejected with %d (not retried)", n.ID, resp.StatusCode)
	}
	return nil
}

// visible returns ev as the wallet's bell shows it; false when it does not.
func (f *notificationFeed) visible(ctx context.Context, ev AuditEvent, wallet string, roles []Role) (out NodeNotification, ok bool, err error) {
	prefs := f.activeSettings()
	n, ok := notificationFor(ev, wallet, roles)
	if !ok || !prefs.allows(n) {
		return n, false, nil
	}
	goneThrough, gone, err := f.reads.DismissState(ctx, wallet)
	if err != nil || n.ID <= goneThrough || gone[n.ID] {
		return n, false, err
	}
	through, read, err := f.reads.ReadState(ctx, wallet)
	n.Read = n.ID <= through || read[n.ID]
	return n, err == nil, err
}

// handlePush serves /api/v1/notifications/push*. The endpoint URL is a
// capability, so it travels in bodies, never in a query string.
func (dr *DashboardRouter) handlePush(w http.ResponseWriter, r *http.Request, path, wallet string) {
	p := dr.push
	if path == pushPath && r.Method == http.MethodGet {
		key := ""
		if p != nil {
			key = p.cfg.Keys.Public
		}
		writeJSON(w, http.StatusOK, map[string]any{"enabled": key != "", "public_key": key})
		return
	}
	if p == nil {
		WriteCatalogError(w, r, ErrCodeNotFound)
		return
	}
	var body struct {
		pushsub.Input
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Endpoint == "" {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	ctx := r.Context()
	switch {
	case path == pushPath+"/subscriptions/status" && r.Method == http.MethodPost:
		ok, err := p.cfg.Store.Has(ctx, wallet, body.Endpoint)
		dr.respond(w, r, http.StatusOK, map[string]any{"subscribed": ok}, err)
	case path == pushPath+"/subscriptions" && r.Method == http.MethodDelete:
		dr.respond(w, r, http.StatusOK, map[string]any{"ok": true}, p.cfg.Store.Delete(ctx, wallet, body.Endpoint))
	case path == pushPath+"/subscriptions" && r.Method == http.MethodPost:
		err := pushsub.CheckEndpoint(p.guard, body.Endpoint, p.cfg.DevHost)
		if err == nil && !pushsub.ValidKeys(body.Keys.P256dh, body.Keys.Auth) {
			err = pushsub.ErrInvalid
		}
		if errors.Is(err, pushsub.ErrInvalid) {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		lang := "en"
		if strings.HasPrefix(strings.ToLower(body.Lang), "tr") {
			lang = "tr"
		}
		dr.respond(w, r, http.StatusOK, map[string]any{"ok": true}, p.cfg.Store.Save(ctx, embassydb.PushSubscription{
			Endpoint: body.Endpoint, Wallet: wallet, P256dh: body.Keys.P256dh, Auth: body.Keys.Auth, Lang: lang,
		}))
	default:
		WriteCatalogError(w, r, ErrCodeNotFound)
	}
}
