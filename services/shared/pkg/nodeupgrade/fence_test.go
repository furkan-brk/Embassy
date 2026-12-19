package nodeupgrade

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDispatchHoldsUncertainOperationsAndDrainsAdmittedSends(t *testing.T) {
	s := State{Dir: t.TempDir()}
	var calls atomic.Int32
	started, proceed, sent := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := s.Dispatch("report", func() (Receipt, error) {
			calls.Add(1)
			close(started)
			<-proceed
			return Receipt{}, errors.New("connection lost after submission")
		})
		sent <- err
	}()
	<-started
	require.NoError(t, s.pause())
	_, err := s.Enter()
	require.ErrorIs(t, err, ErrPaused)
	drained := make(chan error, 1)
	go func() { drained <- s.drain(t.Context()) }()
	select {
	case <-drained:
		t.Fatal("snapshot could start before dispatch completed")
	case <-time.After(75 * time.Millisecond):
	}
	close(proceed)
	require.ErrorIs(t, <-sent, ErrUncertain)
	require.NoError(t, <-drained)
	require.NoError(t, s.unpause())
	_, err = s.Dispatch("report", func() (Receipt, error) {
		calls.Add(1)
		return Receipt{}, nil
	})
	require.ErrorIs(t, err, ErrUncertain)
	require.EqualValues(t, 1, calls.Load())
}

func TestConfirmedExternalReceiptReconcilesAnUncertainOperation(t *testing.T) {
	s := State{Dir: t.TempDir()}
	_, err := s.Dispatch("campaign", func() (Receipt, error) {
		return Receipt{}, errors.New("connection closed")
	})
	require.ErrorIs(t, err, ErrUncertain)
	known := Receipt{Reference: "verified-sms", At: time.Now().UTC()}
	require.NoError(t, s.Confirm("campaign", known))
	require.Error(t, s.Confirm("unknown-operation", known))
	require.Error(t, s.Confirm("campaign", known))
	got, err := s.Dispatch("campaign", func() (Receipt, error) {
		t.Fatal("confirmed campaign was sent again")
		return Receipt{}, nil
	})
	require.NoError(t, err)
	require.Equal(t, known, got)
}
