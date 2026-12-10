package enum

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"strings"

	"golang.org/x/tools/go/packages"
)

func discoverEnumTypes(pkgs []*packages.Package) []string {
	typeSet := make(map[string]struct{})
	var declaredTypes []string
	var namesVars []string

	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			if isGeneratedOrTestFile(pkg, file) {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch spec := n.(type) {
				case *ast.TypeSpec:
					if spec.Name != nil && spec.Name.Name != "" {
						if _, ok := typeSet[spec.Name.Name]; !ok {
							typeSet[spec.Name.Name] = struct{}{}
							declaredTypes = append(declaredTypes, spec.Name.Name)
						}
					}
				case *ast.ValueSpec:
					for _, ident := range spec.Names {
						if strings.HasSuffix(ident.Name, "Names") && len(ident.Name) > len("Names") {
							namesVars = append(namesVars, ident.Name)
						}
					}
				}
				return true
			})
		}
	}

	var matched []string
	seenMatched := make(map[string]struct{})
	for _, nv := range namesVars {
		prefix := strings.TrimSuffix(nv, "Names")
		for _, dt := range declaredTypes {
			if lowerFirst(dt) == prefix {
				if _, ok := seenMatched[dt]; !ok {
					seenMatched[dt] = struct{}{}
					matched = append(matched, dt)
				}
			}
		}
	}
	return matched
}

func checkTypeAndNamesMap(pkgs []*packages.Package, dir, typeName, namesVar string) error {
	seenLabels := make(map[string]string)
	foundType := false
	foundNames := false
	var dupErr error

	for _, pkg := range pkgs {
		for _, file := range pkg.Syntax {
			if isGeneratedOrTestFile(pkg, file) {
				continue
			}

			ast.Inspect(file, func(n ast.Node) bool {
				if dupErr != nil {
					return false
				}
				switch spec := n.(type) {
				case *ast.TypeSpec:
					if spec.Name != nil && spec.Name.Name == typeName {
						foundType = true
					}
				case *ast.ValueSpec:
					for i, nameIdent := range spec.Names {
						if nameIdent.Name != namesVar || i >= len(spec.Values) {
							continue
						}
						foundNames = true
						lit, ok := spec.Values[i].(*ast.CompositeLit)
						if !ok {
							return false
						}
						for _, elt := range lit.Elts {
							kv, ok := elt.(*ast.KeyValueExpr)
							if !ok {
								continue
							}
							strLit, ok := kv.Value.(*ast.BasicLit)
							if !ok || strLit.Kind != token.STRING {
								continue
							}
							label := strings.Trim(strLit.Value, "\"`")
							keyExpr := exprString(pkg.Fset, kv.Key)
							if prevKey, exists := seenLabels[label]; exists {
								dupErr = fmt.Errorf("duplicate label %q for %s and %s in %s", label, prevKey, keyExpr, namesVar)
								return false
							}
							seenLabels[label] = keyExpr
						}
					}
				}
				return true
			})

			if dupErr != nil {
				return dupErr
			}
		}
	}

	if !foundType {
		return fmt.Errorf("type %q not found in %s", typeName, dir)
	}
	if !foundNames {
		return fmt.Errorf("map %q not found in %s", namesVar, dir)
	}
	return nil
}

func exprString(fset *token.FileSet, e ast.Expr) string {
	var b bytes.Buffer
	_ = format.Node(&b, fset, e)
	return b.String()
}
