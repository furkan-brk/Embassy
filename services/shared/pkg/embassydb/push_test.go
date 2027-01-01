package embassydb

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestPushStore(t *testing.T) {
	ctx := context.Background()
	db, err := gorm.Open(sqlite.Open("file:pushstore?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	p := NewPush(db)
	save := func(wallet, endpoint string) {
		t.Helper()
		if err := p.Save(ctx, PushSubscription{Endpoint: endpoint, Wallet: wallet, P256dh: "k", Auth: "a", Lang: "tr"}); err != nil {
			t.Fatal(err)
		}
	}
	has := func(wallet, endpoint string) bool {
		t.Helper()
		ok, err := p.Has(ctx, wallet, endpoint)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}

	save("0xAB", "https://push/1")
	if !has("0xab", "https://push/1") || has("0xcd", "https://push/1") {
		t.Fatal("subscription is not scoped to its wallet")
	}
	if err := p.Delete(ctx, "0xcd", "https://push/1"); err != nil || !has("0xab", "https://push/1") {
		t.Fatalf("another wallet deleted the row (%v)", err)
	}
	// The same browser with another wallet moves.
	save("0xcd", "https://push/1")
	if has("0xab", "https://push/1") || !has("0xcd", "https://push/1") {
		t.Fatal("subscription did not move")
	}
	for i := range maxPushDevices + 3 {
		save("0xef", fmt.Sprintf("https://push/many/%02d", i))
	}
	all, err := p.All(ctx)
	if err != nil || len(all) != maxPushDevices+1 || all[0].Lang != "tr" {
		t.Fatalf("all = %d %v", len(all), err)
	}

	if _, ok, err := p.Cursor(ctx); ok || err != nil {
		t.Fatalf("fresh cursor = %v %v", ok, err)
	}
	for _, idx := range []int64{4, 9} {
		if err := p.SetCursor(ctx, idx); err != nil {
			t.Fatal(err)
		}
	}
	if idx, ok, err := p.Cursor(ctx); idx != 9 || !ok || err != nil {
		t.Fatalf("cursor = %d %v %v", idx, ok, err)
	}
}
