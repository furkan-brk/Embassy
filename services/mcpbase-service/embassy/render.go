// Writes the finished report document in a throw-away sandbox container and
// checks that the document still says what the checked draft said.

package embassy

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/middleware"
)

// The model's draft may be shaped by text an attacker planted in the source
// data. The document is therefore produced away from the node's keys, database
// and network: cmd/foreignrunner starts one container per report (no network,
// read-only disk, no credentials) and runs OUR fixed script on the draft.
// Nothing the model wrote is ever executed.

//go:embed render_document.py
var renderScript string

// maxDocumentBytes bounds the answer read from the sandbox service.
const maxDocumentBytes = 8 << 20

// documentTimeout covers creating the container, the script and the clean-up;
// the first call after an install may also wait for the image.
const documentTimeout = 90 * time.Second

// Document is a draft to be written out: Format is "json", "csv" or "text".
type Document struct {
	RunID     string
	Format    string
	Delimiter string
	Draft     string
}

// DocumentRenderer writes a document outside the node process.
type DocumentRenderer interface {
	Render(ctx context.Context, d Document) (string, error)
}

// SandboxRenderer renders through the internal API of cmd/foreignrunner.
type SandboxRenderer struct {
	url, token string
	http       *http.Client
}

// NewSandboxRenderer validates the service address. The token is the one
// shared with the sandbox service.
func NewSandboxRenderer(baseURL, token string) (*SandboxRenderer, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("the sandbox address must be an http(s) URL")
	}
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("the sandbox token is empty")
	}
	return &SandboxRenderer{url: strings.TrimRight(u.String(), "/") + "/internal/foreign/run", token: token,
		http: &http.Client{Timeout: documentTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// Render implements DocumentRenderer. Errors never contain the draft.
func (s *SandboxRenderer) Render(ctx context.Context, d Document) (string, error) {
	body, err := json.Marshal(map[string]any{
		"runtime": "python", "code": renderScript, "input": d.Draft,
		"vars": map[string]string{"format": d.Format, "delimiter": d.Delimiter},
		// The service limits calls per wallet; every run is its own caller.
		"wallet": d.RunID, "run_key": d.RunID, "node_id": "report-document",
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(middleware.InternalServiceTokenHeader, s.token)
	resp, err := s.http.Do(req)
	if err != nil {
		return "", errors.New("the sandbox service is unreachable")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxDocumentBytes+1))
	if err != nil || len(raw) > maxDocumentBytes {
		return "", errors.New("the sandbox answer could not be read")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the sandbox service answered %d", resp.StatusCode)
	}
	var out struct {
		Output string `json:"output"`
		Error  string `json:"error"`
	}
	if json.Unmarshal(raw, &out) != nil {
		return "", errors.New("the sandbox answer could not be read")
	}
	if out.Error != "" {
		// The traceback may quote the draft.
		return "", errors.New("the document script failed in the sandbox")
	}
	return out.Output, nil
}

// renderDocument writes the checked draft through r.Documents. The answer is
// not trusted either: it must carry exactly the draft's content and pass the
// template and egress checks again.
func (r *Runner) renderDocument(ctx context.Context, runID, draft string, a Assignment) (string, error) {
	d := Document{RunID: runID, Format: "text", Draft: draft}
	switch {
	case a.Format == "csv" && a.CSV != nil:
		d.Format, d.Delimiter = "csv", a.CSV.Delimiter
	case json.Valid([]byte(draft)):
		d.Format = "json"
	}
	doc, err := r.Documents.Render(ctx, d)
	if err != nil {
		return "", err
	}
	if !sameContent(d, doc) {
		return "", errors.New("the sandbox changed the content of the report")
	}
	checked, violations := r.checkOutput(doc, a)
	if len(violations) > 0 {
		return "", errors.New("the finished document failed the template or egress policy")
	}
	return checked, nil
}

func sameContent(d Document, doc string) bool {
	if d.Format == "csv" {
		a, errA := csvRecords(d.Draft, d.Delimiter)
		b, errB := csvRecords(doc, d.Delimiter)
		return errA == nil && errB == nil && slices.EqualFunc(a, b, slices.Equal[[]string])
	}
	a, errA := canon.ReportContentHash(d.Format, []byte(d.Draft))
	b, errB := canon.ReportContentHash(d.Format, []byte(doc))
	return errA == nil && errB == nil && a == b
}

func csvRecords(text, delimiter string) ([][]string, error) {
	rd := csv.NewReader(strings.NewReader(text))
	rd.FieldsPerRecord = -1
	if delimiter != "" {
		rd.Comma = []rune(delimiter)[0]
	}
	return rd.ReadAll()
}
