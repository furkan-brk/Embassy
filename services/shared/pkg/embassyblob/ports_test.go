package embassyblob

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
)

func TestPortsAdapter(t *testing.T) {
	st, err := New(NewMemObjectStore(), NewMemCatalog(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	var p embassyports.IBlobStore = st.Ports()
	ctx := context.Background()
	env, id := sealedEnvelope(t, 64)
	if err := p.Put(ctx, id, "bogus", env); err == nil {
		t.Fatal("unknown kind accepted")
	}
	if err := p.Put(ctx, [32]byte{9}, "payload", []byte("plaintext")); err == nil {
		t.Fatal("plaintext accepted")
	}
	if err := p.Put(ctx, id, "payload", env); err != nil {
		t.Fatal(err)
	}
	got, err := p.Get(ctx, id)
	if err != nil || !bytes.Equal(got, env) {
		t.Fatalf("get = %q, %v", got, err)
	}
	if err := p.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Get(ctx, id); !errors.Is(err, embassyports.ErrNotFound) || !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}
