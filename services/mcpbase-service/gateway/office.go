// The Excel form of a report: as a file, and read-only in ONLYOFFICE on a page
// of its own.

package gateway

import (
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/mcpbase-service/reportxlsx"
	"github.com/agenttale/shared/pkg/canon"
	"github.com/golang-jwt/jwt/v5"
)

const (
	officeTicketTTL = 5 * time.Minute
	// Workbooks wait in memory, so their number is bounded.
	officeMaxTickets = 32
	officeMinSecret  = 32

	xlsxMIME = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// OfficeConfig points the node at its own ONLYOFFICE Docs server.
type OfficeConfig struct {
	URL     string // origin the browser loads the viewer from
	Secret  string // JWT secret shared with that server
	NodeURL string // origin under which that server reaches this node
}

// OfficeViewer hands a workbook to ONLYOFFICE through a short-lived ticket.
type OfficeViewer struct {
	cfg     OfficeConfig
	now     func() time.Time
	mu      sync.Mutex
	tickets map[string]officeTicket
}

type officeTicket struct {
	name    string
	body    []byte
	turkish bool
	expires time.Time
}

// NewOfficeViewer returns nil without an error when no server is configured.
func NewOfficeViewer(cfg OfficeConfig) (*OfficeViewer, error) {
	if cfg.URL == "" {
		return nil, nil
	}
	for _, o := range []*string{&cfg.URL, &cfg.NodeURL} {
		u, err := url.Parse(strings.TrimRight(strings.TrimSpace(*o), "/"))
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil ||
			strings.ContainsAny(u.Host, "*;, '\"") {
			return nil, fmt.Errorf("%q is not an origin like https://office.example.com", *o)
		}
		*o = u.Scheme + "://" + u.Host
	}
	if len(cfg.Secret) < officeMinSecret {
		return nil, fmt.Errorf("the ONLYOFFICE JWT secret needs at least %d characters", officeMinSecret)
	}
	return &OfficeViewer{cfg: cfg, now: time.Now, tickets: map[string]officeTicket{}}, nil
}

// issue keeps the workbook for one viewing and returns the page's path.
func (o *OfficeViewer) issue(name string, body []byte, turkish bool) string {
	id := rand.Text()
	now := o.now()
	o.mu.Lock()
	defer o.mu.Unlock()
	oldest := ""
	for k, t := range o.tickets {
		if !now.Before(t.expires) {
			delete(o.tickets, k)
		} else if oldest == "" || t.expires.Before(o.tickets[oldest].expires) {
			oldest = k
		}
	}
	if len(o.tickets) >= officeMaxTickets {
		delete(o.tickets, oldest)
	}
	o.tickets[id] = officeTicket{name: name, body: body, turkish: turkish, expires: now.Add(officeTicketTTL)}
	return "/office/" + id
}

func (o *OfficeViewer) ticket(id string) (officeTicket, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	t, ok := o.tickets[id]
	return t, ok && o.now().Before(t.expires)
}

// config is the viewer's setup, signed so that nobody can point the server at
// another file or turn editing on.
func (o *OfficeViewer) config(id string, t officeTicket, mobile bool) (map[string]any, error) {
	kind := "desktop"
	if mobile {
		kind = "mobile"
	}
	lang := "en"
	if t.turkish {
		lang = "tr"
	}
	cfg := jwt.MapClaims{
		"documentType": "cell",
		"type":         kind,
		"width":        "100%",
		"height":       "100%",
		"document": map[string]any{
			"fileType": "xlsx",
			// Random, so nobody can name another reader's cached copy.
			"key":   id,
			"title": t.name,
			"url":   o.cfg.NodeURL + "/office/" + id + "/file",
			"permissions": map[string]any{
				"edit": false, "comment": false, "review": false, "fillForms": false, "modifyFilter": false,
				"chat": false, "download": true, "print": true, "copy": true,
			},
		},
		"editorConfig": map[string]any{
			"mode": "view",
			"lang": lang,
			"customization": map[string]any{
				// Reading needs no name, comments or plugins.
				"anonymous": map[string]any{"request": false},
				"comments":  false,
				"plugins":   false,
				"feedback":  false,
			},
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, cfg).SignedString([]byte(o.cfg.Secret))
	if err != nil {
		return nil, err
	}
	cfg["token"] = token
	return cfg, nil
}

//go:embed office.html
var officeFS embed.FS

var officePage = template.Must(template.ParseFS(officeFS, "office.html"))

// serve answers /office/{ticket} and /office/{ticket}/file. The ticket is the
// only credential: the ONLYOFFICE server has no panel login.
func (o *OfficeViewer) serve(w http.ResponseWriter, r *http.Request, id string, file bool) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	var t officeTicket
	ok := false
	if o != nil {
		t, ok = o.ticket(id)
	}
	if file {
		if !ok {
			WriteCatalogError(w, r, ErrCodeNotFound)
			return
		}
		h.Set("Content-Type", xlsxMIME)
		h.Set("Content-Disposition", `attachment; filename="`+t.name+`"`)
		_, _ = w.Write(t.body)
		return
	}
	nonce := rand.Text()
	view := map[string]any{"Nonce": nonce, "Turkish": isTurkish(r.Header.Get("Accept-Language"))}
	office := ""
	status := http.StatusGone
	if ok {
		cfg, err := o.config(id, t, strings.Contains(r.UserAgent(), "Mobi"))
		if err != nil {
			WriteError(w, r, err)
			return
		}
		status = http.StatusOK
		office = " " + o.cfg.URL
		view["Turkish"], view["Name"], view["Config"] = t.turkish, t.name, cfg
		view["Script"], view["File"] = o.cfg.URL+"/web-apps/apps/api/documents/api.js", "/office/"+id+"/file"
	}
	// The viewer's origin is allowed here and nowhere else in the panel.
	h.Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; "+
		"img-src data:; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'"+office+"; frame-src"+orNone(office))
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = officePage.Execute(w, view)
}

func orNone(origin string) string {
	if origin == "" {
		return " 'none'"
	}
	return origin
}

// --- Report endpoints --------------------------------------------------------

var fileNameUnsafe = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

func workbookName(reportID string) string {
	id := fileNameUnsafe.ReplaceAllString(strings.TrimPrefix(reportID, "0x"), "")
	return "embassy-report-" + id[:min(len(id), 16)] + ".xlsx"
}

// approvalWorkbook is the Excel form of a report this node prepared.
func (dr *DashboardRouter) approvalWorkbook(r *http.Request, id string) ([]byte, error) {
	rep, err := dr.ports.Approval.GetApproval(r.Context(), id)
	if err != nil {
		return nil, err
	}
	// The summary holds the exact text that is hashed and signed.
	body, format, hash := []byte(text(rep, "summary")), text(rep, "format"), text(rep, "contentHash")
	if hash != "" {
		if got, err := canon.ReportContentHash(format, body); err != nil || !strings.EqualFold(got, hash) {
			return nil, NewCatalogError(ErrCodeTamperDetected, "the report no longer matches its content hash")
		}
	}
	return buildWorkbook(r, format, body, reportxlsx.Meta{ReportID: id, AgreementID: text(rep, "agreementId"), ContentHash: hash})
}

// inboundWorkbook is the Excel form of a received report. read is the port's
// preview or download: both check the Officer, the verified state and the
// hash, and each leaves its own audit entry.
func (dr *DashboardRouter) inboundWorkbook(r *http.Request, actor, id string, download bool) ([]byte, error) {
	info, err := dr.ports.Delivery.GetInbound(r.Context(), id)
	if err != nil {
		return nil, err
	}
	read := dr.ports.Delivery.PreviewInbound
	if download {
		read = dr.ports.Delivery.DownloadInbound
	}
	rep, err := read(r.Context(), actor, id)
	if err != nil {
		return nil, err
	}
	var body []byte
	switch c := rep["content"].(type) {
	case json.RawMessage:
		body = c
	case string:
		body = []byte(c)
	default:
		if body, err = json.Marshal(c); err != nil {
			return nil, err
		}
	}
	return buildWorkbook(r, text(rep, "format"), body, reportxlsx.Meta{
		ReportID: id, AgreementID: text(info, "agreementId"), Sender: text(info, "sender"), ContentHash: text(info, "anchoredHash"),
	})
}

func buildWorkbook(r *http.Request, format string, body []byte, m reportxlsx.Meta) ([]byte, error) {
	m.Turkish = isTurkish(r.Header.Get("Accept-Language"))
	out, err := reportxlsx.Build(format, body, m)
	switch {
	case errors.Is(err, reportxlsx.ErrTooLarge):
		return nil, NewCatalogError(ErrCodePayloadTooLarge, err.Error())
	case err != nil:
		return nil, NewCatalogError(ErrCodeBadRequest, err.Error())
	}
	return out, nil
}

func text(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

// routeWorkbook serves GET {report}/xlsx (the file) and POST
// {report}/xlsx/view (a ticket for the viewer page).
func (dr *DashboardRouter) routeWorkbook(w http.ResponseWriter, r *http.Request, cleanPath, method, actor string) bool {
	base, view := strings.CutSuffix(cleanPath, "/xlsx/view")
	if !view {
		var file bool
		if base, file = strings.CutSuffix(cleanPath, "/xlsx"); !file {
			return false
		}
	}
	if (view && method != http.MethodPost) || (!view && method != http.MethodGet) {
		return false
	}
	approvalID, approval := extractSingleParam("/api/v1/approvals/{reportId}", base)
	inboundID, inbound := extractSingleParam("/api/v1/inbound/{id}", base)
	if !approval && !inbound {
		return false
	}
	w.Header().Set("Cache-Control", "no-store")
	if view && dr.office == nil {
		WriteCatalogError(w, r, ErrCodeServiceUnavailable)
		return true
	}
	var body []byte
	var err error
	name := workbookName(approvalID + inboundID)
	if approval {
		body, err = dr.approvalWorkbook(r, approvalID)
	} else {
		body, err = dr.inboundWorkbook(r, actor, inboundID, !view)
	}
	if err != nil {
		WriteError(w, r, err)
		return true
	}
	if view {
		writeJSON(w, http.StatusOK, map[string]any{"url": dr.office.issue(name, body, isTurkish(r.Header.Get("Accept-Language")))})
		return true
	}
	writeJSON(w, http.StatusOK, map[string]any{"filename": name, "content": base64.StdEncoding.EncodeToString(body)})
	return true
}

// withOffice tells the panel whether to offer the viewer.
func (dr *DashboardRouter) withOffice(report map[string]any) map[string]any {
	if report != nil && dr.office != nil {
		report["officeViewer"] = true
	}
	return report
}
