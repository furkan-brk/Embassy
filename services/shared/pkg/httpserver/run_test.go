package httpserver

import (
	"context"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// An in-flight request finishes after the stop signal; the hook runs; Run
// returns nil.
func TestRunContextGracefulShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte("done"))
	})
	srv := New(ln.Addr().String(), mux)

	ctx, cancel := context.WithCancel(context.Background())
	var hooked atomic.Bool
	runErr := make(chan error, 1)
	go func() {
		runErr <- RunContext(ctx, srv, func() error { return srv.Serve(ln) }, func() { hooked.Store(true) })
	}()

	respCh := make(chan *http.Response, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err != nil {
			t.Errorf("in-flight request failed: %v", err)
			respCh <- nil
			return
		}
		respCh <- resp
	}()
	<-started
	cancel()

	if resp := <-respCh; resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("in-flight request was cut off: %v", resp)
	}
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("RunContext = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RunContext did not return")
	}
	if !hooked.Load() {
		t.Fatal("onShutdown hook not called")
	}
}

// A listen error comes back without waiting for a signal.
func TestRunContextListenError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	srv := New(ln.Addr().String(), http.NewServeMux()) // port already taken
	done := make(chan error, 1)
	go func() { done <- RunContext(context.Background(), srv, srv.ListenAndServe) }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("want listen error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("listen error not returned")
	}
}
