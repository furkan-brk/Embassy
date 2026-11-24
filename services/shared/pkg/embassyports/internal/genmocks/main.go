// Command genmocks writes hand-readable function-field mocks for every
// interface in embassyports (F-FND-02: "her arayüz için elle yazılmış mock,
// mockgen bağımlılığı eklenmez"). It uses only go/ast, so regenerating needs
// nothing but the Go toolchain:
//
//	go generate ./pkg/embassyports/
//
// Each mock has one <Method>Fn field per method. A call with no Fn set
// returns zero values and embassyports.ErrNotImplemented when the method
// returns an error, so an unexpected call fails loudly in tests.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const pkgPath = "github.com/agenttale/shared/pkg/embassyports"

func main() {
	in := flag.String("in", "ports.go", "file declaring the interfaces")
	out := flag.String("out", "mocks/mocks.go", "output file")
	flag.Parse()

	src, err := Generate(*in)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(*out, src, 0o644); err != nil {
		log.Fatal(err)
	}
}

// Generate returns the formatted mocks source for the interfaces in inFile.
// Every exported type declared in the package directory is qualified with
// the embassyports package name.
func Generate(inFile string) ([]byte, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, filepath.Dir(inFile), func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return nil, err
	}
	local := map[string]bool{}
	for _, p := range pkgs {
		for _, f := range p.Files {
			for _, d := range f.Decls {
				if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.TYPE {
					for _, s := range gd.Specs {
						local[s.(*ast.TypeSpec).Name.Name] = true
					}
				}
			}
		}
	}

	file, err := parser.ParseFile(fset, inFile, nil, 0)
	if err != nil {
		return nil, err
	}

	var body bytes.Buffer
	var assertions []string
	var names []string
	specs := map[string]*ast.TypeSpec{}
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, s := range gd.Specs {
			ts := s.(*ast.TypeSpec)
			if _, ok := ts.Type.(*ast.InterfaceType); ok {
				names = append(names, ts.Name.Name)
				specs[ts.Name.Name] = ts
			}
		}
	}
	sort.Strings(names)

	for _, name := range names {
		ts := specs[name]
		it := ts.Type.(*ast.InterfaceType)
		typeParams := map[string]bool{}
		tparamDecl, tparamUse := "", ""
		if ts.TypeParams != nil {
			var decl, use []string
			for _, f := range ts.TypeParams.List {
				for _, n := range f.Names {
					typeParams[n.Name] = true
					decl = append(decl, n.Name+" "+render(fset, f.Type, local, typeParams))
					use = append(use, n.Name)
				}
			}
			tparamDecl = "[" + strings.Join(decl, ", ") + "]"
			tparamUse = "[" + strings.Join(use, ", ") + "]"
		}

		fmt.Fprintf(&body, "// %s is a function-field mock of embassyports.%s.\n", name, name)
		fmt.Fprintf(&body, "type %s%s struct {\n", name, tparamDecl)
		type method struct {
			name, params, args, results string
			resultTypes                 []string
		}
		var methods []method
		for _, m := range it.Methods.List {
			ft, ok := m.Type.(*ast.FuncType)
			if !ok || len(m.Names) == 0 {
				continue // embedded interface: none in embassyports today
			}
			var params, args []string
			i := 0
			for _, p := range ft.Params.List {
				t := render(fset, p.Type, local, typeParams)
				if len(p.Names) == 0 {
					n := fmt.Sprintf("p%d", i)
					params = append(params, n+" "+t)
					args = append(args, n)
					i++
					continue
				}
				for _, n := range p.Names {
					params = append(params, n.Name+" "+t)
					args = append(args, n.Name)
					i++
				}
			}
			var results []string
			if ft.Results != nil {
				for _, r := range ft.Results.List {
					t := render(fset, r.Type, local, typeParams)
					count := len(r.Names)
					if count == 0 {
						count = 1
					}
					for k := 0; k < count; k++ {
						results = append(results, t)
					}
				}
			}
			res := ""
			switch len(results) {
			case 0:
			case 1:
				res = " " + results[0]
			default:
				res = " (" + strings.Join(results, ", ") + ")"
			}
			methods = append(methods, method{m.Names[0].Name, strings.Join(params, ", "), strings.Join(args, ", "), res, results})
			fmt.Fprintf(&body, "\t%sFn func(%s)%s\n", m.Names[0].Name, strings.Join(params, ", "), res)
		}
		body.WriteString("}\n\n")

		for _, m := range methods {
			fmt.Fprintf(&body, "func (m *%s%s) %s(%s)%s {\n", name, tparamUse, m.name, m.params, m.results)
			call := fmt.Sprintf("m.%sFn(%s)", m.name, m.args)
			if len(m.resultTypes) == 0 {
				fmt.Fprintf(&body, "\tif m.%sFn != nil {\n\t\t%s\n\t}\n}\n\n", m.name, call)
				continue
			}
			fmt.Fprintf(&body, "\tif m.%sFn != nil {\n\t\treturn %s\n\t}\n", m.name, call)
			var zeros []string
			for i, t := range m.resultTypes {
				if t == "error" {
					zeros = append(zeros, "embassyports.ErrNotImplemented")
					continue
				}
				fmt.Fprintf(&body, "\tvar r%d %s\n", i, t)
				zeros = append(zeros, fmt.Sprintf("r%d", i))
			}
			fmt.Fprintf(&body, "\treturn %s\n}\n\n", strings.Join(zeros, ", "))
		}

		if ts.TypeParams == nil {
			assertions = append(assertions, fmt.Sprintf("\t_ embassyports.%s = (*%s)(nil)", name, name))
		}
	}

	text := body.String()
	var imports []string
	for _, imp := range []struct{ sel, path string }{
		{"context.", "context"}, {"json.", "encoding/json"}, {"http.", "net/http"}, {"time.", "time"},
	} {
		if strings.Contains(text, imp.sel) {
			imports = append(imports, fmt.Sprintf("\t%q", imp.path))
		}
	}
	sort.Strings(imports)

	var out bytes.Buffer
	out.WriteString("// Code generated by internal/genmocks from ports.go; DO NOT EDIT.\n")
	out.WriteString("// Regenerate with: go generate ./pkg/embassyports/\n\n")
	out.WriteString("// Package mocks holds contract-first mocks of the embassyports interfaces.\n")
	out.WriteString("package mocks\n\nimport (\n")
	out.WriteString(strings.Join(imports, "\n"))
	fmt.Fprintf(&out, "\n\n\t%q\n)\n\n", pkgPath)
	out.WriteString("// Compile-time checks: every mock satisfies its interface.\nvar (\n")
	out.WriteString(strings.Join(assertions, "\n"))
	out.WriteString("\n\t_ embassyports.AggregateRepo[embassyports.Agreement] = (*AggregateRepo[embassyports.Agreement])(nil)\n)\n\n")
	out.WriteString(text)
	return format.Source(out.Bytes())
}

// render prints a type expression, qualifying package-local type names.
func render(fset *token.FileSet, e ast.Expr, local, typeParams map[string]bool) string {
	e = qualify(e, local, typeParams)
	var b bytes.Buffer
	if err := printer.Fprint(&b, fset, e); err != nil {
		panic(err)
	}
	return b.String()
}

// qualify returns a copy of e with local exported identifiers rewritten to
// embassyports.<Name>.
func qualify(e ast.Expr, local, typeParams map[string]bool) ast.Expr {
	switch t := e.(type) {
	case *ast.Ident:
		if local[t.Name] && !typeParams[t.Name] {
			return &ast.SelectorExpr{X: ast.NewIdent("embassyports"), Sel: ast.NewIdent(t.Name)}
		}
		return t
	case *ast.StarExpr:
		return &ast.StarExpr{X: qualify(t.X, local, typeParams)}
	case *ast.ArrayType:
		return &ast.ArrayType{Len: t.Len, Elt: qualify(t.Elt, local, typeParams)}
	case *ast.MapType:
		return &ast.MapType{Key: qualify(t.Key, local, typeParams), Value: qualify(t.Value, local, typeParams)}
	case *ast.ChanType:
		return &ast.ChanType{Dir: t.Dir, Value: qualify(t.Value, local, typeParams)}
	case *ast.IndexExpr:
		return &ast.IndexExpr{X: qualify(t.X, local, typeParams), Index: qualify(t.Index, local, typeParams)}
	case *ast.IndexListExpr:
		idx := make([]ast.Expr, len(t.Indices))
		for i, x := range t.Indices {
			idx[i] = qualify(x, local, typeParams)
		}
		return &ast.IndexListExpr{X: qualify(t.X, local, typeParams), Indices: idx}
	case *ast.FuncType:
		ft := &ast.FuncType{Params: qualifyFields(t.Params, local, typeParams)}
		if t.Results != nil {
			ft.Results = qualifyFields(t.Results, local, typeParams)
		}
		return ft
	default:
		return e
	}
}

func qualifyFields(fl *ast.FieldList, local, typeParams map[string]bool) *ast.FieldList {
	if fl == nil {
		return nil
	}
	out := &ast.FieldList{}
	for _, f := range fl.List {
		out.List = append(out.List, &ast.Field{Names: f.Names, Type: qualify(f.Type, local, typeParams)})
	}
	return out
}
