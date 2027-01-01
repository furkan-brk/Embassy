// Proposes a report template from an example CSV or Excel file.

package gateway

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/agenttale/mcpbase-service/templatefile"
)

const templateFileRoute = "/api/v1/templates/from-file"

// MaxTemplateFileBody fits the largest file as base64 JSON.
const MaxTemplateFileBody int64 = templatefile.MaxBytes*4/3 + 64<<10

// Reading a large workbook takes a second and much memory, so one at a time.
var templateFileTurn sync.Mutex

var templateFileErrors = []struct {
	err error
	key string
}{
	{templatefile.ErrUnsupported, "file_type"},
	{templatefile.ErrOldExcel, "file_old_excel"},
	{templatefile.ErrMacros, "file_macros"},
	{templatefile.ErrEncrypted, "file_encrypted"},
	{templatefile.ErrUnreadable, "file_unreadable"},
	{templatefile.ErrEmpty, "file_empty"},
	{templatefile.ErrTooLarge, "file_too_large"},
	{templatefile.ErrSheet, "file_sheet"},
	{templatefile.ErrHeaderRow, "file_header_row"},
}

// templateFromFile answers with a draft. The file is neither stored nor
// logged, and nothing is saved until the Officer saves the template.
func (dr *DashboardRouter) templateFromFile(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Filename  string `json:"filename"`
		Content   string `json:"content"`
		Sheet     string `json:"sheet"`
		HeaderRow int    `json:"headerRow"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxTemplateFileBody)).Decode(&in); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteError(w, r, err)
			return
		}
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	data, err := base64.StdEncoding.DecodeString(in.Content)
	if err != nil {
		WriteCatalogError(w, r, ErrCodeBadRequest)
		return
	}
	templateFileTurn.Lock()
	defer templateFileTurn.Unlock()
	draft, err := templatefile.Convert(templatefile.Input{Filename: in.Filename, Data: data, Sheet: in.Sheet, HeaderRow: in.HeaderRow})
	for _, known := range templateFileErrors {
		if errors.Is(err, known.err) {
			err = NewValidationError(ErrCodeBadRequest, known.key)
			break
		}
	}
	dr.respond(w, r, http.StatusOK, draft, err)
}
