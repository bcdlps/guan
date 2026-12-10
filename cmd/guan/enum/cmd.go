package enum

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

func Run(args []string) error {
	fs := flag.NewFlagSet("ge", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	typeFlag := fs.String("type", "", "comma-separated target enum type names, or 'all' (required)")
	pkgName := fs.String("pkg", "", "target package name (defaults to loaded package name)")
	dir := fs.String("dir", ".", "target package directory")

	if err := fs.Parse(args); err != nil {
		return err
	}

	rawType := strings.TrimSpace(*typeFlag)
	if rawType == "" {
		fs.Usage()
		return fmt.Errorf("-type is required")
	}

	absDir, err := filepath.Abs(*dir)
	if err != nil {
		return fmt.Errorf("resolve dir: %w", err)
	}

	pkgs, err := loadPackageSyntax(absDir)
	if err != nil {
		return err
	}

	resolvedPkg := *pkgName
	if resolvedPkg == "" {
		resolvedPkg = detectPackageName(pkgs, absDir)
	}

	var types []string
	if strings.EqualFold(rawType, "all") {
		types = discoverEnumTypes(pkgs)
		if len(types) == 0 {
			return fmt.Errorf("no enum types with *Names map found in %s", absDir)
		}
	} else {
		types = parseTypeList(rawType)
		if len(types) == 0 {
			fs.Usage()
			return fmt.Errorf("-type is required")
		}
	}

	for _, typ := range types {
		if err := generateForType(absDir, pkgs, resolvedPkg, typ); err != nil {
			return err
		}
	}
	return nil
}

func loadPackageSyntax(dir string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax,
		Dir:  dir,
	}

	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, fmt.Errorf("load package in %s: %w", dir, err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		return nil, fmt.Errorf("package load errors in %s", dir)
	}
	return pkgs, nil
}

func detectPackageName(pkgs []*packages.Package, absDir string) string {
	for _, pkg := range pkgs {
		if pkg.Name != "" {
			return pkg.Name
		}
	}
	return filepath.Base(absDir)
}

func generateForType(absDir string, pkgs []*packages.Package, pkgName, typeName string) error {
	lowerType := lowerFirst(typeName)
	namesVar := lowerType + "Names"

	if err := checkTypeAndNamesMap(pkgs, absDir, typeName, namesVar); err != nil {
		return err
	}

	data := genData{
		PackageName: pkgName,
		TypeName:    typeName,
		Receiver:    "e",
		NamesVar:    namesVar,
		ValuesVar:   lowerType + "Values",
		OptionsFunc: typeName + "Options",
		GenFileName: toSnakeCase(typeName) + "_enum_gen.go",
	}

	formatted, err := renderEnumCode(data)
	if err != nil {
		return fmt.Errorf("render %s: %w", typeName, err)
	}

	outPath := filepath.Join(absDir, data.GenFileName)
	if err := os.WriteFile(outPath, formatted, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}
