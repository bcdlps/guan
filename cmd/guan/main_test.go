package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bcdlps/guan/cmd/guan/enum"
)

func setupTestModule(t *testing.T, sourceCode string) string {
	t.Helper()

	dir := t.TempDir()
	goMod := `module example.com/testpkg

go 1.24

require github.com/bcdlps/guan v0.0.0

replace github.com/bcdlps/guan => ` + repoRoot(t) + `
`
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "order.go"), []byte(sourceCode), 0o644); err != nil {
		t.Fatalf("write order.go: %v", err)
	}
	return dir
}

func repoRoot(t *testing.T) string {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", ".."))
}

func TestRunEnumGenMultipleTypesAndSnakeCase(t *testing.T) {
	src := `package orderenum

type OrderStatus int

const (
	StatusPending OrderStatus = iota + 1
	StatusPaid
	StatusShipped
)

var orderStatusNames = map[OrderStatus]string{
	StatusPending: "pending",
	StatusPaid:    "paid",
	StatusShipped: "shipped",
}

type OrderType int

const (
	TypeStandard OrderType = iota + 1
	TypeExpress
)

var orderTypeNames = map[OrderType]string{
	TypeStandard: "standard",
	TypeExpress:  "express",
}
`
	dir := setupTestModule(t, src)

	if err := enum.Run([]string{"-type=OrderStatus,OrderType", "-dir", dir}); err != nil {
		t.Fatalf("runEnumGen failed: %v", err)
	}

	statusGen, err := os.ReadFile(filepath.Join(dir, "order_status_enum_gen.go"))
	if err != nil {
		t.Fatalf("read order_status_enum_gen.go: %v", err)
	}
	if !strings.Contains(string(statusGen), "package orderenum") || !strings.Contains(string(statusGen), "OrderStatusOptions()") {
		t.Fatalf("unexpected order_status_enum_gen.go content:\n%s", statusGen)
	}

	typeGen, err := os.ReadFile(filepath.Join(dir, "order_type_enum_gen.go"))
	if err != nil {
		t.Fatalf("read order_type_enum_gen.go: %v", err)
	}
	if !strings.Contains(string(typeGen), "package orderenum") || !strings.Contains(string(typeGen), "OrderTypeOptions()") {
		t.Fatalf("unexpected order_type_enum_gen.go content:\n%s", typeGen)
	}
}

func TestRunEnumGenAllTypes(t *testing.T) {
	src := `package orderenum

type OrderStatus int

const StatusPending OrderStatus = 1

var orderStatusNames = map[OrderStatus]string{
	StatusPending: "pending",
}

type OrderType int

const TypeExpress OrderType = 1

var orderTypeNames = map[OrderType]string{
	TypeExpress: "express",
}
`
	dir := setupTestModule(t, src)

	if err := enum.Run([]string{"-type=all", "-dir", dir}); err != nil {
		t.Fatalf("runEnumGen -type=all failed: %v", err)
	}

	for _, wantFile := range []string{"order_status_enum_gen.go", "order_type_enum_gen.go"} {
		if _, err := os.Stat(filepath.Join(dir, wantFile)); err != nil {
			t.Fatalf("expected generated file %s: %v", wantFile, err)
		}
	}
}

func TestRunEnumGenDuplicateLabelError(t *testing.T) {
	src := `package orderenum

type OrderStatus int

const (
	StatusPending OrderStatus = 1
	StatusPaid    OrderStatus = 2
)

var orderStatusNames = map[OrderStatus]string{
	StatusPending: "same_label",
	StatusPaid:    "same_label",
}
`
	dir := setupTestModule(t, src)

	err := enum.Run([]string{"-type=OrderStatus", "-dir", dir})
	if err == nil {
		t.Fatal("expected error for duplicate label, got nil")
	}
	if !strings.Contains(err.Error(), "duplicate label") {
		t.Fatalf("expected duplicate label error, got: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "order_status_enum_gen.go")); !os.IsNotExist(statErr) {
		t.Fatalf("expected generated file not to exist on error, stat err: %v", statErr)
	}
}

func TestPrintRootUsage(t *testing.T) {
	var buf bytes.Buffer
	printRootUsage(&buf)

	out := buf.String()
	for _, want := range []string{
		"guan <command> [flags]",
		"ge",
		"Generate enum helper methods and reverse maps",
		"help",
		"Show this help message",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("usage missing %q:\n%s", want, out)
		}
	}
}
