package guan

import (
	"bytes"
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	ErrInvalidValue   = errors.New("invalid enum value")
	ErrNotStringJSON  = errors.New("enum JSON value must be a string")
	ErrNilDestination = errors.New("enum destination pointer is nil")
)

type IntegerEnum interface {
	~uint8 | ~uint16 | ~uint32 | ~uint64 | ~int | ~int8 | ~int16 | ~int32 | ~int64
}

type EnumOption struct {
	Value int64  `json:"value"`
	Label string `json:"label"`
}

func EnumValid[T comparable](names map[T]string, v T) bool {
	_, ok := names[v]
	return ok
}

func EnumValidate[T comparable](names map[T]string, v T) error {
	if _, ok := names[v]; !ok {
		return fmt.Errorf("%w: %v", ErrInvalidValue, v)
	}
	return nil
}

func EnumString[T comparable](names map[T]string, v T) string {
	if name, ok := names[v]; ok {
		return name
	}
	return "unknown"
}

func EnumMarshalJSON[T comparable](names map[T]string, v T) ([]byte, error) {
	name, ok := names[v]
	if !ok {
		return nil, fmt.Errorf("%w: %v", ErrInvalidValue, v)
	}
	b, err := json.Marshal(name)
	if err != nil {
		return nil, fmt.Errorf("marshal enum JSON: %w", err)
	}
	return b, nil
}

func EnumUnmarshalJSON[T comparable](values map[string]T, data []byte, dst *T) error {
	if dst == nil {
		return ErrNilDestination
	}
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("%w: got null", ErrNotStringJSON)
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return fmt.Errorf("%w: %w", ErrNotStringJSON, err)
	}
	v, ok := values[s]
	if !ok {
		return fmt.Errorf("%w: %q", ErrInvalidValue, s)
	}
	*dst = v
	return nil
}

func EnumMarshalText[T comparable](names map[T]string, v T) ([]byte, error) {
	name, ok := names[v]
	if !ok {
		return nil, fmt.Errorf("%w: %v", ErrInvalidValue, v)
	}
	return []byte(name), nil
}

func EnumUnmarshalText[T comparable](values map[string]T, data []byte, dst *T) error {
	if dst == nil {
		return ErrNilDestination
	}
	s := strings.TrimSpace(string(data))
	v, ok := values[s]
	if !ok {
		return fmt.Errorf("%w: %q", ErrInvalidValue, s)
	}
	*dst = v
	return nil
}

func EnumOptions[T IntegerEnum](names map[T]string) []EnumOption {
	opts := make([]EnumOption, 0, len(names))
	for v, name := range names {
		opts = append(opts, EnumOption{
			Value: int64(v),
			Label: name,
		})
	}
	slices.SortFunc(opts, func(a, b EnumOption) int {
		return cmp.Compare(a.Value, b.Value)
	})
	return opts
}
