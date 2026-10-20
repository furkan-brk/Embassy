package embassyblob

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/netguard"
)

func TestEndToEnd_PayloadFetchVerifyDecrypt(t *testing.T) {
	a, b := newNode(t), newNode(t)
	plaintext := []byte(`{"tool":"crm/find_customer","args":{"email":"x@example.com"},"requestNonce":"0x07"}`)
	job := sendPayload(t, a, b, 0, plaintext)

	env, err := b.fetcher(a.server).Fetch(context.Background(), FetchRequest{
		Endpoint: a.endpoint(), JobID: job.id, BlobID: job.event.PayloadBlobID, Kind: KindPayload,
		ExpectedHash: job.event.PayloadHash, ExpectedSize: job.event.PayloadSize,
	})
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	got, err := embassycrypto.Open(env, b.encPriv, PayloadAADFor(testChainID, testJobs, job.event))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatal("plaintext mismatch")
	}
	// The job sender holds only ciphertext it cannot read back with its own key.
	if _, err := embassycrypto.Open(env, a.encPriv, PayloadAADFor(testChainID, testJobs, job.event)); err == nil {
		t.Fatal("sender's key must not open the recipient's envelope")
	}
}

func TestHandler_OnlyJobRecipientCanFetchPayload(t *testing.T) {
	a, b, c := newNode(t), newNode(t), newNode(t)
	job := sendPayload(t, a, b, 0, []byte("secret"))
	req := FetchRequest{Endpoint: a.endpoint(), JobID: job.id, BlobID: job.ref.BlobID, Kind: KindPayload,
		ExpectedHash: job.ref.Hash, ExpectedSize: job.ref.Size}

	for name, n := range map[string]*testNode{"stranger": c, "sender itself": a} {
		if _, err := n.fetcher(a.server).Fetch(context.Background(), req); !errors.Is(err, ErrBlobUnavailable) {
			t.Errorf("%s fetched the payload: %v", name, err)
		}
	}
	if _, err := b.fetcher(a.server).Fetch(context.Background(), req); err != nil {
		t.Fatalf("recipient: %v", err)
	}
}

func TestHandler_ResultBlobRoundTrip(t *testing.T) {
	a, b := newNode(t), newNode(t)
	job := sendPayload(t, a, b, 3, []byte("input"))
	result := []byte(`{"ok":true,"content":"done"}`)

	ref, err := b.store.SealResult(context.Background(), ResultParams{
		ChainID: testChainID, Jobs: testJobs, From: a.addr, To: b.addr, RecipientPub: a.encPub,
		FromKeyVersion: a.keyVer, JobID: job.id, PayloadHash: job.ref.Hash,
	}, result)
	if err != nil {
		t.Fatal(err)
	}
	req := FetchRequest{Endpoint: b.endpoint(), JobID: job.id, BlobID: ref.BlobID, Kind: KindResult,
		ExpectedHash: ref.Hash, ExpectedSize: ref.Size}

	// Accepted but not yet Completed on B's index: not served.
	b.jobs.update(job.id, func(j *JobInfo) { j.State = chain.JobStateAccepted })
	if _, err := a.fetcher(b.server).Fetch(context.Background(), req); !errors.Is(err, ErrBlobUnavailable) {
		t.Fatalf("result served before Completed: %v", err)
	}
	doneAt := time.Now()
	b.jobs.update(job.id, func(j *JobInfo) {
		j.State, j.ResultBlobID, j.TerminalAt = chain.JobStateCompleted, ref.BlobID, doneAt
	})
	// Only job.from (A) may fetch a result; B's own wallet and the payload
	// kind are refused.
	if _, err := b.fetcher(b.server).Fetch(context.Background(), req); !errors.Is(err, ErrBlobUnavailable) {
		t.Fatalf("executor fetched its own result: %v", err)
	}
	wrongKind := req
	wrongKind.Kind = KindPayload
	if _, err := a.fetcher(b.server).Fetch(context.Background(), wrongKind); !errors.Is(err, ErrBlobUnavailable) {
		t.Fatalf("result served under payload kind: %v", err)
	}
	env, err := a.fetcher(b.server).Fetch(context.Background(), req)
	if err != nil {
		t.Fatalf("fetch result: %v", err)
	}
	h, err := embassycrypto.ParseHeader(env)
	if err != nil {
		t.Fatal(err)
	}
	ev := &chain.JobCompletedEvent{JobID: job.id, From: a.addr, To: b.addr, ResultHash: ref.Hash,
		ResultBlobID: ref.BlobID, ResultSize: ref.Size, OK: true}
	got, err := embassycrypto.Open(env, a.encPriv, ResultAADFor(testChainID, testJobs, ev, h.KeyVersion, job.ref.Hash))
	if err != nil || !bytes.Equal(got, result) {
		t.Fatalf("open result: %v", err)
	}
	// A result is bound to its payload: a different payloadHash fails.
	if _, err := embassycrypto.Open(env, a.encPriv, ResultAADFor(testChainID, testJobs, ev, h.KeyVersion, [32]byte{1})); err == nil {
		t.Fatal("result opened against the wrong payload")
	}
	// Past TTL after the terminal state: no longer served even if not swept yet.
	b.jobs.update(job.id, func(j *JobInfo) { j.TerminalAt = time.Now().Add(-DefaultTTL - time.Minute) })
	if _, err := a.fetcher(b.server).Fetch(context.Background(), req); !errors.Is(err, ErrBlobUnavailable) {
		t.Fatalf("expired result served: %v", err)
	}
}

func TestHandler_EveryFailureIsTheSame404(t *testing.T) {
	a, b, c := newNode(t), newNode(t), newNode(t)
	job := sendPayload(t, a, b, 0, []byte("p"))
	other := sendPayload(t, a, c, 1, []byte("q")) // a second job, to c
	ep := a.endpoint()
	client := a.server.Client()

	ok := signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now())
	resp, err := client.Do(ok)
	if err != nil {
		t.Fatal(err)
	}
	okBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" ||
		resp.Header.Get("Access-Control-Allow-Origin") != "" || resp.Header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("happy path: %d %v", resp.StatusCode, resp.Header)
	}
	if len(okBody) != int(job.ref.Size) {
		t.Fatal("served length")
	}

	cases := map[string]func() *http.Request{
		"replayed signature": func() *http.Request { return ok.Clone(context.Background()) },
		"stale ts": func() *http.Request {
			return signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now()-301)
		},
		"future ts": func() *http.Request {
			return signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now()+301)
		},
		"stranger wallet": func() *http.Request {
			return signedRequest(t, ep, c.wallet, job.id, job.ref.BlobID, KindPayload, now())
		},
		"blob of another job": func() *http.Request {
			return signedRequest(t, ep, b.wallet, job.id, other.ref.BlobID, KindPayload, now())
		},
		"recipient of other job asks for this blob": func() *http.Request {
			return signedRequest(t, ep, c.wallet, other.id, job.ref.BlobID, KindPayload, now())
		},
		"unknown job": func() *http.Request {
			return signedRequest(t, ep, b.wallet, big.NewInt(12345), job.ref.BlobID, KindPayload, now())
		},
		"unknown blob": func() *http.Request {
			return signedRequest(t, ep, b.wallet, job.id, [32]byte{0xde, 0xad}, KindPayload, now())
		},
		"wrong kind signed": func() *http.Request {
			return signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindResult, now())
		},
		"bad signature": func() *http.Request {
			r := signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now())
			sig := []byte(r.Header.Get(HeaderSig))
			sig[10] ^= 1
			r.Header.Set(HeaderSig, string(sig))
			return r
		},
		"missing signature": func() *http.Request {
			r := signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now())
			r.Header.Del(HeaderSig)
			return r
		},
		"POST": func() *http.Request {
			r := signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now())
			r.Method = http.MethodPost
			return r
		},
		"extra query": func() *http.Request {
			r := signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now())
			r.URL.RawQuery += "&x=1"
			return r
		},
		"uppercase blob id": func() *http.Request {
			r := signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now())
			r.URL.Path = r.URL.Path[:len(r.URL.Path)-64] + strings.ToUpper(r.URL.Path[len(r.URL.Path)-64:])
			return r
		},
		"listing": func() *http.Request {
			r, _ := http.NewRequest(http.MethodGet, ep+PathPrefix, nil)
			return r
		},
	}
	var first []byte
	for name, mk := range cases {
		resp, err := client.Do(mk())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status %d", name, resp.StatusCode)
		}
		if resp.Header.Get("Cache-Control") != "no-store" || resp.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("%s: headers %v", name, resp.Header)
		}
		if first == nil {
			first = body
		} else if !bytes.Equal(first, body) {
			t.Errorf("%s: body differs (%q vs %q) — reveals which check failed", name, body, first)
		}
	}

	// Terminal states and closed jobs: the payload is no longer served.
	for _, st := range []chain.JobState{chain.JobStateRejected, chain.JobStateCancelled, chain.JobStateCompleted, chain.JobStateNone} {
		a.jobs.update(job.id, func(j *JobInfo) { j.State = st })
		resp, err := client.Do(signedRequest(t, ep, b.wallet, job.id, job.ref.BlobID, KindPayload, now()))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("state %v: payload served", st)
		}
	}
}

func TestHandler_WalletRateLimit(t *testing.T) {
	a, b := newNode(t), newNode(t)
	job := sendPayload(t, a, b, 0, []byte("p"))
	h, err := NewHandler(HandlerConfig{Store: a.store, Jobs: a.jobs, Domain: testDomain, Self: a.addr,
		RateLimiter: NewMemRateLimiter(2, time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	codes := []int{}
	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		// Distinct ts per request → distinct signatures (replay guard passes).
		h.ServeHTTP(rec, signedRequest(t, "https://a.example/embassy", b.wallet, job.id, job.ref.BlobID, KindPayload, now()-int64(i)))
		codes = append(codes, rec.Code)
	}
	if codes[0] != 200 || codes[1] != 200 || codes[2] != 404 {
		t.Fatalf("codes %v", codes)
	}
}

func TestHandler_ReplayGuardNormalisesV(t *testing.T) {
	a, b := newNode(t), newNode(t)
	job := sendPayload(t, a, b, 0, []byte("p"))
	r1 := signedRequest(t, "https://a.example/embassy", b.wallet, job.id, job.ref.BlobID, KindPayload, now())
	r2 := r1.Clone(context.Background())
	sig := []byte(r2.Header.Get(HeaderSig))
	// 0x…1b/1c (27/28) → 0x…00/01: same signature, other encoding.
	last := sig[len(sig)-2:]
	if string(last) == "1b" {
		copy(last, "00")
	} else {
		copy(last, "01")
	}
	r2.Header.Set(HeaderSig, string(sig))
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r1)
	if rec.Code != 200 {
		t.Fatalf("first: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	a.handler.ServeHTTP(rec, r2)
	if rec.Code != 404 {
		t.Fatalf("re-encoded signature replayed: %d", rec.Code)
	}
}

func TestFetcher_Guards(t *testing.T) {
	a, b := newNode(t), newNode(t)
	job := sendPayload(t, a, b, 0, []byte("p"))
	base := FetchRequest{Endpoint: a.endpoint(), JobID: job.id, BlobID: job.ref.BlobID, Kind: KindPayload,
		ExpectedHash: job.ref.Hash, ExpectedSize: job.ref.Size}
	f := b.fetcher(a.server)
	ctx := context.Background()

	t.Run("hash mismatch", func(t *testing.T) {
		r := base
		r.ExpectedHash[0] ^= 1
		if _, err := f.Fetch(ctx, r); !errors.Is(err, ErrHashMismatch) {
			t.Fatal(err)
		}
	})
	t.Run("size mismatch", func(t *testing.T) {
		r := base
		r.ExpectedSize = job.ref.Size * 2
		if _, err := f.Fetch(ctx, r); !errors.Is(err, ErrBlobUnavailable) {
			t.Fatal(err)
		}
		r.ExpectedSize = job.ref.Size / 2
		if _, err := f.Fetch(ctx, r); !errors.Is(err, ErrBlobUnavailable) {
			t.Fatal(err)
		}
	})
	t.Run("too large is refused without a request", func(t *testing.T) {
		before := a.hits.Load()
		r := base
		r.ExpectedSize = DefaultMaxBlobBytes + 1
		if _, err := f.Fetch(ctx, r); !errors.Is(err, ErrBlobTooLarge) {
			t.Fatal(err)
		}
		r.ExpectedSize = 0
		if _, err := f.Fetch(ctx, r); !errors.Is(err, ErrBlobTooLarge) {
			t.Fatal(err)
		}
		if a.hits.Load() != before {
			t.Fatal("oversized blob was requested")
		}
	})
	t.Run("http endpoint refused", func(t *testing.T) {
		for _, ep := range []string{"http://node.example", "https://u:p@node.example", "https://node.example/?q=1", "ftp://x", ""} {
			r := base
			r.Endpoint = ep
			if _, err := f.Fetch(ctx, r); !errors.Is(err, ErrInsecureEndpoint) {
				t.Errorf("%q: %v", ep, err)
			}
		}
	})
	t.Run("private address blocked without allow-list", func(t *testing.T) {
		g := *f
		g.Guard = netguard.New(nil)
		before := a.hits.Load()
		if _, err := g.Fetch(ctx, base); !errors.Is(err, ErrBlobUnavailable) {
			t.Fatal(err)
		}
		if a.hits.Load() != before {
			t.Fatal("netguard let a loopback request through")
		}
	})
	t.Run("redirects are not followed", func(t *testing.T) {
		redir := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, a.server.URL+r.URL.RequestURI(), http.StatusFound)
		}))
		defer redir.Close()
		r := base
		r.Endpoint = redir.URL + "/embassy"
		g := b.fetcher(redir)
		before := a.hits.Load()
		if _, err := g.Fetch(ctx, r); !errors.Is(err, ErrBlobUnavailable) {
			t.Fatal(err)
		}
		if a.hits.Load() != before {
			t.Fatal("redirect followed")
		}
	})
	t.Run("oversized response body is cut", func(t *testing.T) {
		big := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(make([]byte, 4<<20))
		}))
		defer big.Close()
		r := base
		r.Endpoint = big.URL
		if _, err := b.fetcher(big).Fetch(ctx, r); !errors.Is(err, ErrBlobUnavailable) {
			t.Fatal(err)
		}
	})
}

func TestNewHandler_Validation(t *testing.T) {
	a := newNode(t)
	if _, err := NewHandler(HandlerConfig{Store: a.store, Jobs: a.jobs, Domain: testDomain}); err == nil {
		t.Error("missing Self accepted")
	}
	if _, err := NewHandler(HandlerConfig{Store: a.store, Jobs: a.jobs, Self: a.addr}); err == nil {
		t.Error("missing domain chainId accepted")
	}
	if _, err := NewHandler(HandlerConfig{Jobs: a.jobs, Domain: testDomain, Self: a.addr}); err == nil {
		t.Error("missing store accepted")
	}
}
