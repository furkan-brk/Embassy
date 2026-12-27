// Blob store behind embassyports.IBlobStore.

package embassyblob

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

// Ports adapts the store to embassyports.IBlobStore (F-STO-04). Kinds are
// spelled "payload" and "result"; not-found maps to embassyports.ErrNotFound.
func (s *Store) Ports() embassyports.IBlobStore { return blobPorts{s} }

type blobPorts struct{ s *Store }

// KindFromString parses the IBlobStore kind name.
func KindFromString(kind string) (Kind, error) {
	switch kind {
	case "payload":
		return KindPayload, nil
	case "result":
		return KindResult, nil
	}
	return 0, fmt.Errorf("embassyblob: unknown blob kind %q", kind)
}

func mapNotFound(err error) error {
	if errors.Is(err, ErrNotFound) {
		return errors.Join(embassyports.ErrNotFound, err)
	}
	return err
}

func (p blobPorts) Put(ctx context.Context, blobID [32]byte, kind string, envelope []byte) error {
	k, err := KindFromString(kind)
	if err != nil {
		return err
	}
	_, err = p.s.Put(ctx, blobID, k, envelope)
	return err
}

func (p blobPorts) Get(ctx context.Context, blobID [32]byte) ([]byte, error) {
	env, _, err := p.s.Get(ctx, blobID)
	return env, mapNotFound(err)
}

func (p blobPorts) Delete(ctx context.Context, blobID [32]byte) error {
	return mapNotFound(p.s.Delete(ctx, blobID))
}

func (p blobPorts) SweepExpired(ctx context.Context, now time.Time) (int, error) {
	return p.s.Sweep(ctx, now)
}
