package nodelicense

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestActivationPreservesCurrentLicenseOnInvalidRenewal(t *testing.T) {
	modules, packages, c, key := fixture(t)
	store := Store{Path: filepath.Join(t.TempDir(), "node.license"), Node: c.Identity,
		Trusted: map[string]ed25519.PublicKey{"issuer": key.Public().(ed25519.PublicKey)}}
	_, err := store.Current()
	require.ErrorIs(t, err, os.ErrNotExist)
	issue := func(c Contract) []byte {
		raw, err := Issue(modules, packages, c, "issuer", key)
		require.NoError(t, err)
		return raw
	}
	first := issue(c)
	_, err = store.Activate(first)
	require.NoError(t, err)
	var bad envelope
	require.NoError(t, json.Unmarshal(first, &bad))
	bad.Signature[0] ^= 1
	invalid, err := json.Marshal(bad)
	require.NoError(t, err)
	wrongNode := c
	wrongNode.NodeID = "ankara"
	otherLicense := c
	otherLicense.LicenseID, otherLicense.Revision = "other", 2
	for _, tc := range []struct {
		raw  []byte
		want error
	}{
		{invalid, ErrSignature},
		{issue(wrongNode), ErrIdentity},
		{issue(otherLicense), ErrIdentity},
		{first, ErrRevision},
	} {
		_, err := store.Activate(tc.raw)
		require.ErrorIs(t, err, tc.want)
		onDisk, err := os.ReadFile(store.Path)
		require.NoError(t, err)
		require.Equal(t, first, onDisk)
	}
	c.Revision, c.PackageRevision = 2, 2
	_, err = store.Activate(issue(c))
	require.NoError(t, err)
	_, err = store.Activate(first)
	require.ErrorIs(t, err, ErrRevision)
	archived, err := os.ReadFile(filepath.Join(store.Path+".history", "00000000000000000001.license"))
	require.NoError(t, err)
	require.Equal(t, first, archived)
	restarted := Store{Path: store.Path, Node: store.Node, Trusted: store.Trusted}
	current, err := restarted.Current()
	require.NoError(t, err)
	require.EqualValues(t, 2, current.Revision)
	require.Equal(t, "em.tools", current.Modules[0].Module)
}

func TestConcurrentRenewalCommitsHighestRevision(t *testing.T) {
	modules, packages, c, key := fixture(t)
	store := Store{Path: filepath.Join(t.TempDir(), "node.license"), Node: c.Identity,
		Trusted: map[string]ed25519.PublicKey{"issuer": key.Public().(ed25519.PublicKey)}}
	const highest = 12
	var raws [][]byte
	for c.Revision = 1; c.Revision <= highest; c.Revision++ {
		raw, err := Issue(modules, packages, c, "issuer", key)
		require.NoError(t, err)
		raws = append(raws, raw)
	}
	start := make(chan struct{})
	results := make(chan error, highest)
	var group sync.WaitGroup
	for _, raw := range raws {
		group.Go(func() {
			<-start
			_, err := store.Activate(raw)
			results <- err
		})
	}
	close(start)
	group.Wait()
	close(results)
	for err := range results {
		if err != nil {
			require.ErrorIs(t, err, ErrRevision)
		}
	}
	current, err := store.Current()
	require.NoError(t, err)
	require.EqualValues(t, highest, current.Revision)
	entries, err := os.ReadDir(filepath.Dir(store.Path))
	require.NoError(t, err)
	require.True(t, len(entries) == 2 || len(entries) == 3) // active file, process lock, and optional history
	for _, entry := range entries {
		require.NotContains(t, entry.Name(), ".node-license-")
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOnlineActivationUsesSameVerifierAndDoesNotFollowRedirect(t *testing.T) {
	modules, packages, c, key := fixture(t)
	store := Store{Path: filepath.Join(t.TempDir(), "node.license"), Node: c.Identity,
		Trusted: map[string]ed25519.PublicKey{"issuer": key.Public().(ed25519.PublicKey)}}
	raw, err := Issue(modules, packages, c, "issuer", key)
	require.NoError(t, err)
	var calls int
	client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, "https://issuer.example/activate", r.URL.String())
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		var node Identity
		require.NoError(t, json.NewDecoder(r.Body).Decode(&node))
		require.Equal(t, c.Identity, node)
		if calls == 1 {
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(raw))}, nil
		}
		header := http.Header{"Location": []string{"https://elsewhere.example/activate"}}
		return &http.Response{StatusCode: http.StatusTemporaryRedirect, Header: header, Body: http.NoBody}, nil
	})}
	_, err = store.ActivateOnline(t.Context(), "https://issuer.example/activate", "test-token", client)
	require.NoError(t, err)
	_, err = store.ActivateOnline(t.Context(), "https://issuer.example/activate", "test-token", client)
	require.ErrorContains(t, err, fmt.Sprint(http.StatusTemporaryRedirect))
	_, err = store.ActivateOnline(t.Context(), "http://issuer.example/activate", "", client)
	require.ErrorContains(t, err, "HTTPS")
	require.Equal(t, 2, calls)
	after, err := os.ReadFile(store.Path)
	require.NoError(t, err)
	require.Equal(t, raw, after)

	// A transport failure also leaves the deployed file alone.
	client.Transport = transportFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("offline") })
	_, err = store.ActivateOnline(t.Context(), "https://issuer.example/activate", "", client)
	require.ErrorContains(t, err, "offline")
	after, err = os.ReadFile(store.Path)
	require.NoError(t, err)
	require.Equal(t, raw, after)
}
