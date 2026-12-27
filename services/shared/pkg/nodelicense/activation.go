// Stores and replaces the node's licence file.

package nodelicense

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/filelock"
	"github.com/agenttale/shared/pkg/nodeupgrade"
)

var ErrRevision = errors.New("license revision must increase")

// Store manages a license in an operator-owned local state directory.
type Store struct {
	Path                  string
	Node                  Identity
	Trusted               map[string]ed25519.PublicKey
	CheckInstalledRelease func(License) error
}

// Current returns the active licence after checking its signature.
func (s Store) Current() (License, error) {
	file, err := os.Open(s.Path)
	if err != nil {
		return License{}, err
	}
	defer file.Close()
	raw, err := readLicense(file)
	if err != nil {
		return License{}, err
	}
	return Verify(raw, s.Node, s.Trusted)
}

// Activate serializes competing renewals and atomically replaces the active
// file only after verification and a monotonic revision check.
func (s Store) Activate(raw []byte) (License, error) {
	incoming, err := Verify(raw, s.Node, s.Trusted)
	if err != nil {
		return License{}, err
	}
	release, err := nodeupgrade.FromEnv().Enter()
	if err != nil {
		return License{}, err
	}
	defer release()
	lock, err := os.OpenFile(s.Path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return License{}, err
	}
	defer lock.Close()
	if err := filelock.Lock(lock, filelock.Mode{Exclusive: true}); err != nil {
		return License{}, err
	}

	current, err := s.Current()
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return License{}, fmt.Errorf("read installed license: %w", err)
	case current.LicenseID != incoming.LicenseID:
		return License{}, ErrIdentity
	case incoming.Revision <= current.Revision:
		return License{}, ErrRevision
	}
	if s.CheckInstalledRelease != nil {
		if err := s.CheckInstalledRelease(incoming); err != nil {
			return License{}, err
		}
	}
	if current.Revision != 0 {
		if err := archiveRevision(s.Path, current.Revision); err != nil {
			return License{}, fmt.Errorf("archive installed license: %w", err)
		}
	}
	if err := replaceFile(s.Path, raw); err != nil {
		return License{}, err
	}
	return incoming, nil
}

// Archive the verified active revision before replacing it. If activation
// stops before rename, a retry can reuse the archived copy of the active inode.
func archiveRevision(path string, revision uint64) error {
	dir := path + ".history"
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	archive := filepath.Join(dir, fmt.Sprintf("%020d.license", revision))
	if err := os.Link(path, archive); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		activeInfo, activeErr := os.Stat(path)
		archiveInfo, archiveErr := os.Stat(archive)
		if err := errors.Join(activeErr, archiveErr); err != nil {
			return err
		}
		if !os.SameFile(activeInfo, archiveInfo) {
			return errors.New("conflicting license revision in history")
		}
	}
	return atomicfs.SyncDir(dir)
}

func replaceFile(path string, raw []byte) error {
	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, ".node-license-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(raw)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return err
	}
	return atomicfs.SyncDir(dir)
}

// ActivateOnline requests the signed replacement from an explicitly configured
// issuer and submits the response to the same verifier used for local files.
func (s Store) ActivateOnline(ctx context.Context, endpoint, token string, client *http.Client) (License, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return License{}, errors.New("activation requires an HTTPS issuer URL")
	}
	payload, err := json.Marshal(s.Node)
	if err != nil {
		return License{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return License{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	httpClient := http.Client{Timeout: 30 * time.Second}
	if client != nil {
		httpClient = *client
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx, cancel := context.WithTimeout(request.Context(), 30*time.Second)
	defer cancel()
	response, err := httpClient.Do(request.WithContext(ctx))
	if err != nil {
		return License{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return License{}, fmt.Errorf("issuer returned HTTP %d", response.StatusCode)
	}
	raw, err := readLicense(response.Body)
	if err != nil {
		return License{}, err
	}
	return s.Activate(raw)
}

func readLicense(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxFileSize+1))
	if err == nil && len(data) > MaxFileSize {
		err = errors.New("license file too large")
	}
	return data, err
}
