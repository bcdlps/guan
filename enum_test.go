package guan

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"
)

type testStatus int

const (
	statusDeleted testStatus = -1
	statusPending testStatus = 1
	statusPaid    testStatus = 2
	statusInvalid testStatus = 99
)

var testNames = map[testStatus]string{
	statusDeleted: "deleted",
	statusPending: "pending",
	statusPaid:    "paid",
}

var testValues = map[string]testStatus{
	"deleted": statusDeleted,
	"pending": statusPending,
	"paid":    statusPaid,
}

func (s testStatus) MarshalJSON() ([]byte, error) {
	return EnumMarshalJSON(testNames, s)
}

func (s *testStatus) UnmarshalJSON(data []byte) error {
	return EnumUnmarshalJSON(testValues, data, s)
}

func (s testStatus) MarshalText() ([]byte, error) {
	return EnumMarshalText(testNames, s)
}

func (s *testStatus) UnmarshalText(data []byte) error {
	return EnumUnmarshalText(testValues, data, s)
}

func TestEnumValidAndValidate(t *testing.T) {
	if !EnumValid(testNames, statusPaid) {
		t.Fatal("expected statusPaid to be valid")
	}
	if EnumValid(testNames, statusInvalid) {
		t.Fatal("expected statusInvalid to be invalid")
	}

	if err := EnumValidate(testNames, statusPending); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	err := EnumValidate(testNames, statusInvalid)
	if !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
}

func TestEnumString(t *testing.T) {
	if got := EnumString(testNames, statusPaid); got != "paid" {
		t.Fatalf("got %q, want %q", got, "paid")
	}
	if got := EnumString(testNames, statusInvalid); got != "unknown" {
		t.Fatalf("got %q, want %q", got, "unknown")
	}
}

func TestEnumJSONCodec(t *testing.T) {
	raw, err := EnumMarshalJSON(testNames, statusPaid)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if string(raw) != `"paid"` {
		t.Fatalf("got %s, want %q", raw, "paid")
	}

	if _, err := EnumMarshalJSON(testNames, statusInvalid); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}

	var dst testStatus
	if err := EnumUnmarshalJSON(testValues, raw, &dst); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if dst != statusPaid {
		t.Fatalf("got %v, want %v", dst, statusPaid)
	}

	var nilDst *testStatus
	if err := EnumUnmarshalJSON(testValues, raw, nilDst); !errors.Is(err, ErrNilDestination) {
		t.Fatalf("expected ErrNilDestination, got %v", err)
	}

	if err := EnumUnmarshalJSON(testValues, []byte(`123`), &dst); !errors.Is(err, ErrNotStringJSON) {
		t.Fatalf("expected ErrNotStringJSON, got %v", err)
	}

	if err := EnumUnmarshalJSON(testValues, []byte(`"not_exist"`), &dst); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}

	type wrapper struct {
		Status testStatus `json:"status"`
	}
	encoded, err := json.Marshal(wrapper{Status: statusDeleted})
	if err != nil {
		t.Fatalf("wrapper marshal failed: %v", err)
	}
	if string(encoded) != `{"status":"deleted"}` {
		t.Fatalf("got %s, want %s", encoded, `{"status":"deleted"}`)
	}

	var decoded wrapper
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("wrapper unmarshal failed: %v", err)
	}
	if decoded.Status != statusDeleted {
		t.Fatalf("got %v, want %v", decoded.Status, statusDeleted)
	}
}

func TestEnumUnmarshalJSONNonStringsAndPreserveDst(t *testing.T) {
	dst := statusPaid
	for _, raw := range [][]byte{[]byte(`null`), []byte(`true`), []byte(`{}`), []byte(`[]`)} {
		if err := EnumUnmarshalJSON(testValues, raw, &dst); !errors.Is(err, ErrNotStringJSON) {
			t.Fatalf("input %s: expected ErrNotStringJSON, got %v", raw, err)
		}
		if dst != statusPaid {
			t.Fatalf("input %s: expected dst unchanged (%v), got %v", raw, statusPaid, dst)
		}
	}
}

func TestEnumTextCodec(t *testing.T) {
	b, err := EnumMarshalText(testNames, statusPending)
	if err != nil {
		t.Fatalf("marshal text failed: %v", err)
	}
	if string(b) != "pending" {
		t.Fatalf("got %q, want %q", b, "pending")
	}

	var dst testStatus
	if err := EnumUnmarshalText(testValues, []byte("  pending\n"), &dst); err != nil {
		t.Fatalf("unmarshal text with whitespace failed: %v", err)
	}
	if dst != statusPending {
		t.Fatalf("got %v, want %v", dst, statusPending)
	}

	if err := EnumUnmarshalText(testValues, []byte("pending"), nil); !errors.Is(err, ErrNilDestination) {
		t.Fatalf("expected ErrNilDestination, got %v", err)
	}

	if err := EnumUnmarshalText(testValues, []byte("bad"), &dst); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
}

func TestEnumMarshalTextInvalid(t *testing.T) {
	if _, err := EnumMarshalText(testNames, statusInvalid); !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("expected ErrInvalidValue, got %v", err)
	}
}

func TestEnumOptions(t *testing.T) {
	got := EnumOptions(testNames)
	want := []EnumOption{
		{Value: -1, Label: "deleted"},
		{Value: 1, Label: "pending"},
		{Value: 2, Label: "paid"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestEnumOptionsUint64(t *testing.T) {
	type uintCode uint64
	const (
		codeHigh uintCode = 10
		codeLow  uintCode = 2
	)
	names := map[uintCode]string{
		codeHigh: "high",
		codeLow:  "low",
	}

	got := EnumOptions(names)
	want := []EnumOption{
		{Value: 2, Label: "low"},
		{Value: 10, Label: "high"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
