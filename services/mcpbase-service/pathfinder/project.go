// Finds OpenAPI files in a project folder.

package pathfinder

// project.go walks a source tree for OpenAPI/Swagger spec files and turns each
// into a "spec_file" candidate. It reads files only (no execution, no network)
// and skips the usual heavy/irrelevant directories. Because the on-prem binary
// has no LLM key, this source just *locates* specs — the platform runs any
// inference when the user turns a find into a ToolSet.

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/agenttale/embassy-service/embassy/openapi"
	"github.com/agenttale/shared/pkg/discovery"
)

// maxSpecFileSize caps a spec file we will read+parse.
const maxSpecFileSize = 2 << 20 // 2 MiB

// specFileNames are the base filenames recognised as an API spec.
var specFileNames = map[string]bool{
	"openapi.json": true, "openapi.yaml": true, "openapi.yml": true,
	"swagger.json": true, "swagger.yaml": true, "swagger.yml": true,
	"api-docs.json": true,
}

// skipDirs are never descended into during the walk.
var skipDirs = map[string]bool{
	"node_modules": true, ".git": true, "vendor": true,
	"dist": true, "build": true, ".dart_tool": true,
}

// scanProject walks ProjectDir and parses every recognised spec file.
func (e *Engine) scanProject() []discovery.Candidate {
	root := strings.TrimSpace(e.cfg.ProjectDir)
	if root == "" {
		return nil
	}
	var out []discovery.Candidate
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries, keep walking
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !specFileNames[strings.ToLower(d.Name())] {
			return nil
		}
		if info, ierr := d.Info(); ierr != nil || info.Size() > maxSpecFileSize {
			return nil
		}
		body, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		doc, perr := openapi.Parse(body)
		if perr != nil {
			return nil
		}
		c := discovery.Candidate{
			Source: "project", Name: firstNonEmpty(doc.Title, filepath.Base(path)),
			SpecURL: path, Kind: "spec_file", ToolCount: len(doc.Tools),
			Suggested: discovery.SuggestKind("spec_file"),
		}
		for _, t := range doc.Tools {
			addFeature(&c, firstNonEmpty(t.Description, t.Name))
		}
		out = append(out, c)
		return nil
	})
	return out
}
