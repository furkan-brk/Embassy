// Named secrets a wallet stores for imported Langflow and Python nodes;
// values never leave encrypted storage.

package embassy

// foreign_credentials.go keeps the named secrets that imported components
// (Langflow nodes with an API-key field) need, per wallet.
//
//   - REST for the wallet that owns them: list (names + masked), put, delete.
//     Values are write-only.
//   - One internal route the workflow runner calls: resolve names to values for
//     the wallet that is running a workflow.
//
// A workflow refers to a credential by NAME. Resolution is always (running
// wallet, name) — never by id and never by the wallet that authored the graph —
// so publishing, forking or importing a workflow cannot move a secret to another
// wallet.

import (
	"errors"
	"fmt"
	"github.com/agenttale/embassy-service/apierr"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	maxForeignCredentialsPerWallet = 50
	maxForeignCredentialValueBytes = 8 << 10
)

var (
	// ErrInvalidCredential marks a name or value the caller got wrong.
	ErrInvalidCredential = errors.New("embassy: invalid credential")
	// ErrCredentialNotFound is a delete of a name the wallet does not have.
	ErrCredentialNotFound = errors.New("embassy: credential not found")
)

var foreignCredentialName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,62}$`)

// ForeignCredentialInfo is what the owner sees: never the value.
type ForeignCredentialInfo struct {
	Name      string `json:"name"`
	Masked    string `json:"masked"`
	UpdatedAt string `json:"updated_at"`
}

func credWallet(wallet string) string { return strings.ToLower(strings.TrimSpace(wallet)) }

// maskSecret shows enough to recognise a key without revealing it.
func maskSecret(v string) string {
	r := []rune(v)
	if len(r) <= 8 {
		return "••••"
	}
	return string(r[:3]) + "…" + string(r[len(r)-2:])
}

// PutForeignCredential creates or replaces the wallet's credential called name.
func (s *Service) PutForeignCredential(wallet, name, value string) error {
	wallet = credWallet(wallet)
	if wallet == "" {
		return fmt.Errorf("%w: wallet is required", ErrInvalidCredential)
	}
	if !foreignCredentialName.MatchString(name) {
		return fmt.Errorf("%w: a name is 1-63 letters, digits, '_', '.' or '-', starting with a letter or digit", ErrInvalidCredential)
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w: the value is empty", ErrInvalidCredential)
	}
	if len(value) > maxForeignCredentialValueBytes {
		return fmt.Errorf("%w: the value is larger than %d bytes", ErrInvalidCredential, maxForeignCredentialValueBytes)
	}
	enc, err := crypto.Encrypt(value, s.encKey)
	if err != nil {
		return fmt.Errorf("credential encryption unavailable: %w", err)
	}

	var row models.ForeignCredential
	err = database.DB.Where("wallet = ? AND name = ?", wallet, name).First(&row).Error
	switch {
	case err == nil:
		return database.DB.Model(&row).Updates(map[string]any{"value_enc": enc, "value_masked": maskSecret(value)}).Error
	case errors.Is(err, gorm.ErrRecordNotFound):
		var n int64
		if err := database.DB.Model(&models.ForeignCredential{}).Where("wallet = ?", wallet).Count(&n).Error; err != nil {
			return err
		}
		if n >= maxForeignCredentialsPerWallet {
			return fmt.Errorf("%w: at most %d credentials per wallet", ErrInvalidCredential, maxForeignCredentialsPerWallet)
		}
		return database.DB.Create(&models.ForeignCredential{
			Wallet: wallet, Name: name, ValueEnc: enc, ValueMasked: maskSecret(value),
		}).Error
	default:
		return err
	}
}

// ListForeignCredentials returns the wallet's credentials without their values.
func (s *Service) ListForeignCredentials(wallet string) ([]ForeignCredentialInfo, error) {
	var rows []models.ForeignCredential
	if err := database.DB.Where("wallet = ?", credWallet(wallet)).Order("name ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ForeignCredentialInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, ForeignCredentialInfo{Name: r.Name, Masked: r.ValueMasked, UpdatedAt: r.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z")})
	}
	return out, nil
}

// DeleteForeignCredential removes one of the wallet's credentials.
func (s *Service) DeleteForeignCredential(wallet, name string) error {
	res := database.DB.Where("wallet = ? AND name = ?", credWallet(wallet), name).Delete(&models.ForeignCredential{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCredentialNotFound
	}
	return nil
}

// ResolveForeignCredentials decrypts the named credentials of one wallet — the
// one running a workflow. A name the wallet does not have is reported as
// missing rather than failing the call, so the caller can say which one.
func (s *Service) ResolveForeignCredentials(wallet string, names []string) (values map[string]string, missing []string, err error) {
	values = map[string]string{}
	want := map[string]bool{}
	for _, n := range names {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	if len(want) == 0 {
		return values, nil, nil
	}
	list := make([]string, 0, len(want))
	for n := range want {
		list = append(list, n)
	}
	var rows []models.ForeignCredential
	if err := database.DB.Where("wallet = ? AND name IN ?", credWallet(wallet), list).Find(&rows).Error; err != nil {
		return nil, nil, err
	}
	for _, r := range rows {
		plain, derr := crypto.Decrypt(r.ValueEnc, s.encKey)
		if derr != nil {
			return nil, nil, fmt.Errorf("credential %q cannot be decrypted: %w", r.Name, derr)
		}
		values[r.Name] = plain
		delete(want, r.Name)
	}
	for n := range want {
		missing = append(missing, n)
	}
	sort.Strings(missing)
	return values, missing, nil
}

// ── HTTP ─────────────────────────────────────────────────────────────────────

// ListForeignCredentials handles GET /api/v1/foreign-credentials.
func (h *Handler) ListForeignCredentials(c *gin.Context) {
	list, err := h.svc.ListForeignCredentials(c.GetString("wallet"))
	if err != nil {
		apierr.JSON(c, http.StatusInternalServerError, "could not list credentials")
		return
	}
	c.JSON(http.StatusOK, gin.H{"credentials": list})
}

// PutForeignCredential handles PUT /api/v1/foreign-credentials/:name.
func (h *Handler) PutForeignCredential(c *gin.Context) {
	var req struct {
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		apierr.JSON(c, http.StatusBadRequest, "invalid body")
		return
	}
	if err := h.svc.PutForeignCredential(c.GetString("wallet"), c.Param("name"), req.Value); err != nil {
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "saved"})
}

// DeleteForeignCredential handles DELETE /api/v1/foreign-credentials/:name.
func (h *Handler) DeleteForeignCredential(c *gin.Context) {
	if err := h.svc.DeleteForeignCredential(c.GetString("wallet"), c.Param("name")); err != nil {
		apierr.JSON(c, statusFor(err), err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// InternalResolveForeignCredentials handles POST /internal/foreign-credentials/
// resolve: {wallet, names[]} → {values, missing}. Only the workflow runner calls
// it (INTERNAL_SERVICE_TOKEN; /internal is also refused at the edge). The values
// are never logged.
func (h *Handler) InternalResolveForeignCredentials(c *gin.Context) {
	var req struct {
		Wallet string   `json:"wallet"`
		Names  []string `json:"names"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Wallet) == "" || len(req.Names) > maxForeignCredentialsPerWallet {
		apierr.JSON(c, http.StatusBadRequest, "wallet and at most 50 names are required")
		return
	}
	values, missing, err := h.svc.ResolveForeignCredentials(req.Wallet, req.Names)
	if err != nil {
		apierr.JSON(c, http.StatusInternalServerError, "could not resolve credentials")
		return
	}
	c.JSON(http.StatusOK, gin.H{"values": values, "missing": missing})
}
