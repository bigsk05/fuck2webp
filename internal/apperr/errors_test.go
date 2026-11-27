package apperr_test

import (
	"errors"
	"strings"
	"testing"

	"fuck2webp/internal/apperr"
)

// TestWrapPreservesSentinelAndCause checks that both wrapped errors remain reachable
func TestWrapPreservesSentinelAndCause(t *testing.T) {
	cause := errors.New("cause")
	err := apperr.WithResourceID(
		apperr.WithContext(apperr.Wrap(apperr.ErrDecode, cause), "decode input"),
		"a.png",
	)

	if !errors.Is(err, apperr.ErrDecode) {
		t.Fatal("sentinel error not found")
	}
	if !errors.Is(err, cause) {
		t.Fatal("cause error not found")
	}

	var target *apperr.Error
	if !errors.As(err, &target) {
		t.Fatalf("wrapper type not found: %T", err)
	}
	if target.Context() != "decode input" {
		t.Fatalf("context = %q", target.Context())
	}
	if target.ResourceID() != "a.png" {
		t.Fatalf("resource id = %q", target.ResourceID())
	}
	if strings.HasSuffix(target.Error(), ".") || strings.ContainsAny(target.Error(), "。!?") {
		t.Fatalf("message has sentence punctuation: %q", target.Error())
	}
}

// TestWithContextOnPlainError checks that a plain sentinel can be enriched
func TestWithContextOnPlainError(t *testing.T) {
	err := apperr.WithContext(apperr.ErrInvalidArgument, "missing input path")

	if !errors.Is(err, apperr.ErrInvalidArgument) {
		t.Fatal("sentinel error not found")
	}
	var target *apperr.Error
	if !errors.As(err, &target) {
		t.Fatalf("wrapper type not found: %T", err)
	}
	if target.Context() != "missing input path" {
		t.Fatalf("context = %q", target.Context())
	}
}

// TestNilErrors checks that wrapping helpers keep nil errors nil
func TestNilErrors(t *testing.T) {
	if apperr.Wrap(nil, nil) != nil {
		t.Fatal("Wrap should keep nil")
	}
	if apperr.WithContext(nil, "context") != nil {
		t.Fatal("WithContext should keep nil")
	}
	if apperr.WithResourceID(nil, "id") != nil {
		t.Fatal("WithResourceID should keep nil")
	}
}
