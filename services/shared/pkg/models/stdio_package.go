// Approved command-line MCP packages.

package models

import "time"

// Stdio package catalog statuses.
const (
	StdioPackagePending  = "pending"
	StdioPackageApproved = "approved"
	StdioPackageRejected = "rejected"
)

// StdioPackage is one entry of the admin-curated catalog of packages a
// "local command" (Kind=="stdio_mcp") toolset may run. The catalog is the
// security boundary of that feature: a user never supplies the argv that gets
// executed — they name a package, and the platform runs CanonicalArgs, which an
// admin approved at one exact Version. A row starts "pending" when any wallet
// requests an unknown package/version and only an admin can approve it.
//
// (command, package, version) is UNIQUE so repeated requests for the same
// package collapse into one row.
type StdioPackage struct {
	ID      uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Command string `gorm:"column:command;size:16;not null;uniqueIndex:idx_stdio_package,priority:1" json:"command"`  // npx|uvx|deno
	Package string `gorm:"column:package;size:200;not null;uniqueIndex:idx_stdio_package,priority:2" json:"package"` // e.g. @modelcontextprotocol/server-github
	Version string `gorm:"column:version;size:64;not null;uniqueIndex:idx_stdio_package,priority:3" json:"version"`  // exact, never a range
	// CanonicalArgs is the JSON-encoded argv (without the command) that actually
	// runs, e.g. ["-y","pkg@1.2.3"]. Always built by the platform, never copied
	// from user input.
	CanonicalArgs string `gorm:"column:canonical_args;type:text;not null" json:"canonical_args"`
	// AllowUserArgs lets a caller append extra arguments after CanonicalArgs
	// (e.g. a project path). Each must match ArgPattern when that is set.
	AllowUserArgs bool   `gorm:"column:allow_user_args" json:"allow_user_args"`
	ArgPattern    string `gorm:"column:arg_pattern;size:200" json:"arg_pattern,omitempty"`
	// RequiredEnv is a JSON array of env var names the package needs (API keys).
	RequiredEnv string    `gorm:"column:required_env;type:text" json:"required_env,omitempty"`
	Status      string    `gorm:"column:status;size:16;not null;default:'pending';index" json:"status"`
	RequestedBy string    `gorm:"column:requested_by;size:64" json:"requested_by,omitempty"`
	ApprovedBy  string    `gorm:"column:approved_by;size:64" json:"approved_by,omitempty"`
	Note        string    `gorm:"column:note;type:text" json:"note,omitempty"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (StdioPackage) TableName() string { return "stdio_packages" }
