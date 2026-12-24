package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

type endpoint struct {
	Group, Method, Path string
	Params, Result      string
	Types               string
	SPI                 bool
}

func title(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

var initialism = regexp.MustCompile(`(Id|Url|Sku|Spu|Sms|Api|Http|Isv|Json|Spi)(s?)([A-Z]|$)`)

func publicName(name string) string {
	if strings.Contains(name, "_") {
		var joined strings.Builder
		for _, word := range strings.Split(name, "_") {
			if word != "" {
				joined.WriteString(title(word))
			}
		}
		name = joined.String()
	}
	for {
		next := initialism.ReplaceAllStringFunc(name, func(part string) string {
			m := initialism.FindStringSubmatch(part)
			return strings.ToUpper(m[1]) + m[2] + m[3]
		})
		if next == name {
			return name
		}
		name = next
	}
}

func sourceVersion(source string) (string, error) {
	src, err := parser.ParseFile(token.NewFileSet(), filepath.Join(source, "core", "constant.go"), nil, 0)
	if err != nil {
		return "", err
	}
	for _, decl := range src.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.CONST {
			continue
		}
		for _, spec := range d.Specs {
			v := spec.(*ast.ValueSpec)
			if len(v.Names) == 1 && v.Names[0].Name == "DoudianSdkVersion" && len(v.Values) == 1 {
				if lit, ok := v.Values[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					return strconv.Unquote(lit.Value)
				}
			}
		}
	}
	return "", fmt.Errorf("missing DoudianSdkVersion")
}

// The directory identifies the Go namespace. The provider's GetUrlPath is authoritative on the wire.
func readEndpoint(dir string, spi bool) (endpoint, error) {
	parts := strings.Split(filepath.Base(dir), "_")
	if len(parts) < 2 {
		return endpoint{}, fmt.Errorf("invalid endpoint directory %s", dir)
	}
	for i, s := range parts {
		if !token.IsIdentifier(s) {
			return endpoint{}, fmt.Errorf("invalid endpoint name %q", s)
		}
		parts[i] = title(s)
	}
	group := parts[0]
	method := strings.Join(parts[1:], "")
	if spi {
		method = group + method
		group = "SPI"
	}
	if group == "Token" {
		group = "Auth"
	}
	if group == "Order" {
		method = strings.TrimPrefix(method, "Order")
	}
	e := endpoint{Group: publicName(group), Method: publicName(method), SPI: spi}
	e.Params = e.Method + "Params"
	e.Result = e.Method + "Result"
	for _, side := range []string{"request", "response"} {
		files, err := filepath.Glob(filepath.Join(dir, side, "*.go"))
		if err != nil || len(files) != 1 {
			return e, fmt.Errorf("expected one %s source in %s", side, dir)
		}
		if err := e.extract(files[0], side == "request"); err != nil {
			return e, fmt.Errorf("%s: %w", files[0], err)
		}
	}
	if !spi && (!strings.HasPrefix(e.Path, "/") || strings.ReplaceAll(e.Path[1:], "/", "_") != filepath.Base(dir)) {
		return e, fmt.Errorf("check path %q in %s", e.Path, dir)
	}
	return e, nil
}

func (e *endpoint) extract(file string, request bool) error {
	fset := token.NewFileSet()
	src, err := parser.ParseFile(fset, file, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	suffix, member, prefix := "Response", "Data", e.Result
	if request {
		suffix, member, prefix = "Request", "Param", e.Params
	}
	var types []*ast.TypeSpec
	var root ast.Expr
	for _, decl := range src.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.Name == "GetUrlPath" && d.Body != nil && len(d.Body.List) == 1 {
				ret, ok := d.Body.List[0].(*ast.ReturnStmt)
				if !ok || len(ret.Results) != 1 {
					return fmt.Errorf("invalid GetUrlPath")
				}
				lit, ok := ret.Results[0].(*ast.BasicLit)
				if !ok {
					return fmt.Errorf("expected literal path")
				}
				e.Path, err = strconv.Unquote(lit.Value)
				if err != nil {
					return err
				}
			}
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				typ := spec.(*ast.TypeSpec)
				st, ok := typ.Type.(*ast.StructType)
				if !ok {
					return fmt.Errorf("unsupported type %s", typ.Name)
				}
				// Only the outer wrapper embeds the original SDK's base request/response.
				if strings.HasSuffix(typ.Name.Name, suffix) && len(st.Fields.List) > 0 && len(st.Fields.List[0].Names) == 0 {
					for _, f := range st.Fields.List {
						if len(f.Names) == 1 && f.Names[0].Name == member {
							root = f.Type
						}
					}
					continue
				}
				types = append(types, typ)
			}
		}
	}
	if root == nil {
		return fmt.Errorf("missing %s", member)
	}
	if ptr, ok := root.(*ast.StarExpr); ok {
		root = ptr.X
	}
	types = reachable(root, types)
	rootID, _ := root.(*ast.Ident)
	names := map[string]string{}
	used := map[string]string{}
	for _, typ := range types {
		name := typ.Name.Name
		names[name] = prefix + publicName(name)
		if rootID != nil && name == rootID.Name {
			names[name] = prefix
		}
		if other, ok := used[names[name]]; ok {
			return fmt.Errorf("ambiguous type names %s and %s", name, other)
		}
		used[names[name]] = name
	}
	// Qualify nested types per endpoint, including types inside slices and maps.
	rename := func(expr ast.Expr) string {
		ast.Inspect(expr, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && names[id.Name] != "" {
				id.Name = names[id.Name]
			}
			return true
		})
		var b bytes.Buffer
		format.Node(&b, fset, expr)
		return b.String()
	}
	var out strings.Builder
	if rootID == nil || names[rootID.Name] == "" {
		fmt.Fprintf(&out, "type %s = %s\n\n", prefix, rename(root))
	}
	for _, typ := range types {
		fmt.Fprintf(&out, "type %s struct {\n", names[typ.Name.Name])
		for _, field := range typ.Type.(*ast.StructType).Fields.List {
			if len(field.Names) != 1 {
				return fmt.Errorf("unexpected embedded field in %s", typ.Name)
			}
			name := publicName(field.Names[0].Name)
			tag := ""
			if field.Tag != nil {
				raw, err := strconv.Unquote(field.Tag.Value)
				if err != nil {
					return err
				}
				tag = reflect.StructTag(raw).Get("json")
			}
			if tag == "" {
				tag = field.Names[0].Name
			}
			t := rename(field.Type)
			if request && !e.SPI {
				// This optional upstream flag uses a plain bool. Preserve explicit false separately.
				if tag == "is_searchable" && t == "bool" {
					t = "*bool"
				}
				if strings.HasPrefix(t, "*") || strings.HasPrefix(t, "[]") || strings.HasPrefix(t, "map[") {
					tag += ",omitzero"
				}
			}
			if !request && !e.SPI && (tag == "id" || strings.HasSuffix(tag, "_id")) && (t == "int64" || t == "string") {
				t = "types.ID"
			}
			if field.Doc != nil {
				for _, line := range strings.Split(strings.TrimSpace(field.Doc.Text()), "\n") {
					fmt.Fprintf(&out, "// %s\n", line)
				}
			}
			fmt.Fprintf(&out, "%s %s `json:%q`\n", name, t, tag)
		}
		out.WriteString("}\n\n")
	}
	e.Types += out.String()
	return nil
}

// Some upstream files contain older, unused variants of the same model.
// Follow only references from Param or Data, retaining the source declaration order.
func reachable(root ast.Expr, all []*ast.TypeSpec) []*ast.TypeSpec {
	byName := make(map[string]*ast.TypeSpec, len(all))
	for _, typ := range all {
		byName[typ.Name.Name] = typ
	}
	seen := map[string]bool{}
	var visit func(ast.Node) bool
	visit = func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || seen[id.Name] || byName[id.Name] == nil {
			return true
		}
		seen[id.Name] = true
		for _, f := range byName[id.Name].Type.(*ast.StructType).Fields.List {
			ast.Inspect(f.Type, visit)
		}
		return true
	}
	ast.Inspect(root, visit)
	var result []*ast.TypeSpec
	for _, typ := range all {
		if seen[typ.Name.Name] {
			result = append(result, typ)
		}
	}
	return result
}
