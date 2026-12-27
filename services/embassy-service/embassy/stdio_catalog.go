// Catalogue of approved MCP packages; only a pinned, approved package can
// be started.

package embassy

// stdio_catalog.go is the security boundary of the "local command" feature.
//
// A stdio toolset runs a package from the public registries (npm, PyPI, JSR)
// inside a sandbox. The sandbox limits the blast radius, but the cheapest
// defence is to never run what a user typed: this file turns a user-supplied
// `.mcp.json`-style (command, args) pair into an IDENTITY — (command, package,
// exact version) — and only runs it when an admin has approved that identity in
// the catalog (models.StdioPackage). What actually executes is the catalog's
// CanonicalArgs, never the user's argv, so flags such as `npx -c`, `-p`,
// `node -e`, `file:`/`git+` specs or `@latest` can't smuggle code in.
//
// Re-resolution runs on every tool call as well as at import time
// (Executor.callStdioMCP), so a revoked package stops working immediately and
// pre-existing rows are covered without a data migration.

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// Resolution statuses returned to the frontend.
const (
	StdioResolveApproved    = "approved"
	StdioResolvePending     = "pending"     // package/version known-shaped but not approved yet; can be requested
	StdioResolveRejected    = "rejected"    // an admin explicitly rejected it
	StdioResolveUnsupported = "unsupported" // cannot be expressed as a catalog identity at all
)

// stdioCatalogCommands is the set of commands the catalog covers. `node`,
// `python` and `python3` are deliberately absent: they run arbitrary scripts
// (`-e`, `-c`) and cannot be reduced to a package identity.
var stdioCatalogCommands = map[string]bool{"npx": true, "uvx": true, "deno": true}

var (
	npmNameRe  = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*$`)
	pyNameRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	versionRe  = regexp.MustCompile(`^[0-9][0-9A-Za-z.+_-]*$`) // exact versions only; no ^ ~ * ranges or dist-tags
	denoFlagRe = regexp.MustCompile(`^(-A|-q|--quiet|--no-prompt|--allow-(net|env|read|write|sys|run|ffi|import)(=[^\s]*)?)$`)
)

// StdioResolution is the outcome of resolving one (command, args) entry.
type StdioResolution struct {
	Status      string   `json:"status"`
	Reason      string   `json:"reason,omitempty"`
	Command     string   `json:"command,omitempty"`
	Package     string   `json:"package,omitempty"`
	Version     string   `json:"version,omitempty"`
	Args        []string `json:"args,omitempty"` // the argv that will run (canonical + user args); only when approved
	RequiredEnv []string `json:"required_env,omitempty"`
	// Rewritten is true when the user's argv differs from what will run
	// (unpinned/@latest version, dropped flags). The UI surfaces it.
	Rewritten bool   `json:"rewritten,omitempty"`
	PackageID uint   `json:"package_id,omitempty"`
	Unpinned  bool   `json:"unpinned,omitempty"`
	Hint      string `json:"hint,omitempty"` // e.g. approved versions when the requested one is not
}

// stdioIdentity is what a parsed invocation names.
type stdioIdentity struct {
	command  string
	pkg      string
	version  string // "" when unpinned or @latest
	userArgs []string
	dropped  bool // user flags that were ignored (deno permission flags, -y)
}

// parseStdioInvocation extracts the package identity from a user argv. It
// returns an error (surfaced as "unsupported") for anything that is not a
// plain "run this published package" invocation.
func parseStdioInvocation(command string, args []string) (*stdioIdentity, error) {
	if !stdioCatalogCommands[command] {
		return nil, fmt.Errorf("%q is not a catalog command (only npx, uvx and deno run published packages)", command)
	}
	for _, a := range args {
		if strings.ContainsRune(a, 0) {
			return nil, errors.New("argument contains a NUL byte")
		}
	}
	id := &stdioIdentity{command: command}
	rest := args

	switch command {
	case "npx":
		for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
			switch rest[0] {
			case "-y", "--yes", "-q", "--quiet":
				id.dropped = true // always part of the canonical argv; not user-controlled
			default:
				return nil, fmt.Errorf("npx flag %q is not allowed", rest[0])
			}
			rest = rest[1:]
		}
		if len(rest) == 0 {
			return nil, errors.New("no package given")
		}
		name, ver, err := splitSpec(rest[0], "@", npmNameRe, true)
		if err != nil {
			return nil, err
		}
		id.pkg, id.version, id.userArgs = name, ver, rest[1:]

	case "uvx":
		if len(rest) == 0 {
			return nil, errors.New("no package given")
		}
		if strings.HasPrefix(rest[0], "-") {
			return nil, fmt.Errorf("uvx flag %q is not allowed", rest[0])
		}
		spec := strings.Replace(rest[0], "==", "@", 1) // PyPI "==" and uvx "@" both pin
		name, ver, err := splitSpec(spec, "@", pyNameRe, false)
		if err != nil {
			return nil, err
		}
		id.pkg, id.version, id.userArgs = name, ver, rest[1:]

	case "deno":
		if len(rest) == 0 || rest[0] != "run" {
			return nil, errors.New(`deno must be invoked as "deno run … <npm:|jsr:>package@version"`)
		}
		rest = rest[1:]
		for len(rest) > 0 && strings.HasPrefix(rest[0], "-") {
			if !denoFlagRe.MatchString(rest[0]) {
				return nil, fmt.Errorf("deno flag %q is not allowed", rest[0])
			}
			id.dropped = true // permissions come from the approved catalog entry
			rest = rest[1:]
		}
		if len(rest) == 0 {
			return nil, errors.New("no package given")
		}
		spec := rest[0]
		var scheme string
		switch {
		case strings.HasPrefix(spec, "npm:"):
			scheme, spec = "npm:", strings.TrimPrefix(spec, "npm:")
		case strings.HasPrefix(spec, "jsr:"):
			scheme, spec = "jsr:", strings.TrimPrefix(spec, "jsr:")
		default:
			return nil, errors.New("deno entry must be an npm: or jsr: package (no URLs or local files)")
		}
		name, ver, err := splitSpec(spec, "@", npmNameRe, true)
		if err != nil {
			return nil, err
		}
		id.pkg, id.version, id.userArgs = scheme+name, ver, rest[1:]
	}
	return id, nil
}

// splitSpec splits "name@version" (scoped names keep their leading @). "latest"
// and an absent version both yield version "" (unpinned).
func splitSpec(spec, sep string, nameRe *regexp.Regexp, scoped bool) (name, version string, err error) {
	if spec == "" || strings.ContainsAny(spec, " \t\r\n:\\") || strings.Contains(spec, "..") {
		return "", "", fmt.Errorf("package spec %q is not allowed", spec)
	}
	body := spec
	prefix := ""
	if scoped && strings.HasPrefix(body, "@") {
		prefix, body = "@", body[1:]
	}
	if i := strings.LastIndex(body, sep); i >= 0 {
		name, version = prefix+body[:i], body[i+1:]
	} else {
		name = prefix + body
	}
	if !nameRe.MatchString(name) {
		return "", "", fmt.Errorf("package name %q is not a plain registry package", name)
	}
	if version == "latest" {
		version = ""
	}
	if version != "" && !versionRe.MatchString(version) {
		return "", "", fmt.Errorf("version %q is not an exact version (ranges and tags are not accepted)", version)
	}
	return name, version, nil
}

// canonicalSpecArg renders the package argument for an identity, used when an
// admin-defined default argv is built for a new catalog request.
func canonicalSpecArg(_, pkg, version string) string {
	// npx: pkg@ver · uvx: pkg@ver · deno: pkg already carries its npm:/jsr: prefix.
	return pkg + "@" + version
}

// defaultCanonicalArgs is the argv suggested for a fresh request; an admin can
// edit it on approval (e.g. to widen deno permissions).
func defaultCanonicalArgs(command, pkg, version string) []string {
	spec := canonicalSpecArg(command, pkg, version)
	switch command {
	case "npx":
		return []string{"-y", spec}
	case "deno":
		return []string{"run", "--allow-net", "--allow-env", spec}
	default:
		return []string{spec}
	}
}

// ResolveStdio maps a user's (command, args) onto the catalog. It never
// returns an argv derived from user flags: Args is set only for approved
// entries and is CanonicalArgs (+ vetted user args).
func (s *Service) ResolveStdio(command string, args []string) StdioResolution {
	command = strings.TrimSpace(command)
	id, err := parseStdioInvocation(command, args)
	if err != nil {
		return StdioResolution{Status: StdioResolveUnsupported, Command: command, Reason: err.Error()}
	}
	res := StdioResolution{Command: id.command, Package: id.pkg, Version: id.version, Unpinned: id.version == ""}

	var rows []models.StdioPackage
	q := database.DB.Where("command = ? AND package = ?", id.command, id.pkg)
	if id.version != "" {
		q = q.Where("version = ?", id.version)
	}
	if err := q.Order("updated_at desc").Find(&rows).Error; err != nil {
		return StdioResolution{Status: StdioResolveUnsupported, Command: command, Reason: "catalog unavailable"}
	}

	var row *models.StdioPackage
	for i := range rows {
		if rows[i].Status == models.StdioPackageApproved {
			row = &rows[i]
			break
		}
	}
	if row == nil {
		if id.version != "" {
			if len(rows) > 0 && rows[0].Status == models.StdioPackageRejected {
				res.Status, res.Reason = StdioResolveRejected, "this package version was rejected by an administrator"
				return res
			}
			if len(rows) > 0 {
				res.Status, res.Reason = StdioResolvePending, "awaiting administrator approval"
				res.PackageID = rows[0].ID
				return res
			}
			// Unknown version: surface any approved sibling versions as a hint.
			var sib []models.StdioPackage
			database.DB.Where("command = ? AND package = ? AND status = ?", id.command, id.pkg, models.StdioPackageApproved).
				Order("updated_at desc").Limit(5).Find(&sib)
			for _, p := range sib {
				res.Hint += p.Version + " "
			}
			res.Hint = strings.TrimSpace(res.Hint)
		} else {
			res.Reason = "pin an exact version (package@x.y.z) to request approval"
			res.Status = StdioResolvePending
			return res
		}
		res.Status, res.Reason = StdioResolvePending, "not in the approved catalog; request approval"
		return res
	}

	// Approved row found.
	res.Version = row.Version
	res.PackageID = row.ID
	var canon []string
	if err := json.Unmarshal([]byte(row.CanonicalArgs), &canon); err != nil || len(canon) == 0 {
		res.Status, res.Reason = StdioResolveUnsupported, "catalog entry is corrupt"
		return res
	}
	if err := checkUserArgs(row, id.userArgs); err != nil {
		res.Status, res.Reason = StdioResolveUnsupported, err.Error()
		return res
	}
	if row.RequiredEnv != "" {
		_ = json.Unmarshal([]byte(row.RequiredEnv), &res.RequiredEnv)
	}
	res.Status = StdioResolveApproved
	res.Args = append(append([]string{}, canon...), id.userArgs...)
	res.Rewritten = id.version == "" || id.dropped || !sameArgs(args, res.Args)
	return res
}

func sameArgs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// checkUserArgs applies the catalog entry's policy to the arguments that follow
// the package. Without an explicit pattern a flag-looking argument is refused:
// that is the only way a caller could re-introduce options the admin never saw.
func checkUserArgs(row *models.StdioPackage, userArgs []string) error {
	if len(userArgs) == 0 {
		return nil
	}
	if !row.AllowUserArgs {
		return errors.New("this package does not accept extra arguments")
	}
	var re *regexp.Regexp
	if row.ArgPattern != "" {
		var err error
		if re, err = regexp.Compile("^(?:" + row.ArgPattern + ")$"); err != nil {
			return errors.New("catalog entry has an invalid argument pattern")
		}
	}
	for _, a := range userArgs {
		switch {
		case re != nil && !re.MatchString(a):
			return fmt.Errorf("argument %q does not match the approved pattern", a)
		case re == nil && strings.HasPrefix(a, "-"):
			return fmt.Errorf("argument %q looks like an option and no pattern allows it", a)
		}
	}
	return nil
}

// ErrStdioNotApproved is returned by every enforcement point when an entry does
// not resolve to an approved catalog package. statusFor maps it to 403.
var ErrStdioNotApproved = errors.New("stdio_package_not_approved")

func stdioNotApproved(res StdioResolution) error {
	msg := res.Reason
	if msg == "" {
		msg = res.Status
	}
	return fmt.Errorf("%w: %s", ErrStdioNotApproved, msg)
}

// RequestStdioPackage records (or returns) a pending catalog request. Needs an
// exact version; an identical (command, package, version) request collapses
// into the existing row.
func (s *Service) RequestStdioPackage(wallet, command string, args []string, note string) (*models.StdioPackage, error) {
	id, err := parseStdioInvocation(strings.TrimSpace(command), args)
	if err != nil {
		return nil, err
	}
	if id.version == "" {
		return nil, errors.New("an exact version is required (package@x.y.z)")
	}
	canon, _ := json.Marshal(defaultCanonicalArgs(id.command, id.pkg, id.version))
	row := models.StdioPackage{
		Command: id.command, Package: id.pkg, Version: id.version,
		CanonicalArgs: string(canon), Status: models.StdioPackagePending,
		RequestedBy: wallet, Note: note,
	}
	var existing models.StdioPackage
	err = database.DB.Where("command = ? AND package = ? AND version = ?", id.command, id.pkg, id.version).First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := database.DB.Create(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

// StdioPackageUpdate carries the admin's approval edits.
type StdioPackageUpdate struct {
	CanonicalArgs []string `json:"canonical_args"`
	AllowUserArgs bool     `json:"allow_user_args"`
	ArgPattern    string   `json:"arg_pattern"`
	RequiredEnv   []string `json:"required_env"`
	Note          string   `json:"note"`
}

// ListStdioPackages returns catalog rows, optionally filtered by status.
func (s *Service) ListStdioPackages(status string) ([]models.StdioPackage, error) {
	var rows []models.StdioPackage
	q := database.DB.Order("updated_at desc")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	return rows, q.Find(&rows).Error
}

// DecideStdioPackage approves or rejects a catalog row (admin only — enforced
// at the route). On approval the admin may adjust the argv and arg policy.
func (s *Service) DecideStdioPackage(adminWallet string, id uint, approve bool, up StdioPackageUpdate) (*models.StdioPackage, error) {
	var row models.StdioPackage
	if err := database.DB.First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !approve {
		row.Status = models.StdioPackageRejected
		row.ApprovedBy = adminWallet
		row.Note = up.Note
		return &row, database.DB.Save(&row).Error
	}
	if len(up.CanonicalArgs) > 0 {
		if err := validateCanonicalArgs(&row, up.CanonicalArgs); err != nil {
			return nil, err
		}
		b, _ := json.Marshal(up.CanonicalArgs)
		row.CanonicalArgs = string(b)
	}
	if up.ArgPattern != "" {
		if _, err := regexp.Compile(up.ArgPattern); err != nil {
			return nil, fmt.Errorf("arg_pattern is not a valid regular expression: %v", err)
		}
	}
	row.AllowUserArgs = up.AllowUserArgs
	row.ArgPattern = up.ArgPattern
	if len(up.RequiredEnv) > 0 {
		b, _ := json.Marshal(up.RequiredEnv)
		row.RequiredEnv = string(b)
	}
	row.Note = up.Note
	row.Status = models.StdioPackageApproved
	row.ApprovedBy = adminWallet
	return &row, database.DB.Save(&row).Error
}

// validateCanonicalArgs keeps an admin edit honest: the edited argv must still
// reference exactly the package and version of the row, so approving
// "left-pad@1.3.0" can't be edited into running something else.
func validateCanonicalArgs(row *models.StdioPackage, args []string) error {
	want := canonicalSpecArg(row.Command, row.Package, row.Version)
	found := false
	for _, a := range args {
		if a == want {
			found = true
		}
		if row.Command == "npx" && (a == "-c" || a == "--call" || a == "-p" || a == "--package") {
			return fmt.Errorf("npx flag %q is not allowed in a catalog entry", a)
		}
	}
	if !found {
		return fmt.Errorf("canonical_args must contain %q", want)
	}
	return nil
}
