package corelang

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestStructAlignmentSavings(t *testing.T) {
	bad, good := StructSizes()
	if good >= bad {
		t.Fatalf("expected aligned struct (%dB) to be smaller than unaligned (%dB)", good, bad)
	}
	// On 64-bit platforms: 24B vs 16B
	if bad == 24 && good != 16 {
		t.Fatalf("expected 16 bytes for AlignedStruct on 64-bit, got %d", good)
	}
}

func TestSafeSubslicePreventsAliasingMutation(t *testing.T) {
	base := []int{10, 20, 30, 40}
	sub := SafeSubslice(base, 0, 2)
	sub = append(sub, 999)

	// Because capacity was clamped to 2, base[2] must remain untouched!
	if base[2] != 30 {
		t.Fatalf("expected base[2] == 30, got %d (aliasing leak!)", base[2])
	}
	if !reflect.DeepEqual(sub, []int{10, 20, 999}) {
		t.Fatalf("unexpected subslice: %v", sub)
	}
}

func TestReverseUTF8AndSortedKeys(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"golang", "gnalog"},
		{"Go🚀日本語", "語本日🚀oG"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := ReverseUTF8(tc.in); got != tc.want {
			t.Errorf("ReverseUTF8(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	m := map[string]int{"zeta": 1, "alpha": 2, "mid": 3}
	gotKeys := SortedKeys(m)
	wantKeys := []string{"alpha", "mid", "zeta"}
	if !reflect.DeepEqual(gotKeys, wantKeys) {
		t.Fatalf("SortedKeys = %v, want %v", gotKeys, wantKeys)
	}
}

func TestTypedNilTrapAndErrorWrapping(t *testing.T) {
	// Proves the typed-nil trap: BrokenTypedNil(false) is unexpectedly NON-NIL!
	if err := BrokenTypedNil(false); err == nil {
		t.Fatalf("expected BrokenTypedNil(false) to return a non-nil typed-nil interface")
	}
	if err := SafeErrorReturn(false); err != nil {
		t.Fatalf("expected SafeErrorReturn(false) == nil, got %v", err)
	}

	wrapped := WrapLookupError("user:42", ErrNotFound)
	if !errors.Is(wrapped, ErrNotFound) {
		t.Fatalf("expected errors.Is(wrapped, ErrNotFound) == true")
	}

	var valErr *ValidationError
	if err := SafeErrorReturn(true); !errors.As(err, &valErr) || valErr.Field != "email" {
		t.Fatalf("expected ValidationError for field email, got %v", err)
	}
}

func TestFunctionalOptionsValidation(t *testing.T) {
	cfg, err := NewServiceConfig(
		WithAddr(":9090"),
		WithReadTimeout(10*time.Second),
		WithMaxConns(512),
		WithMetrics(true),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Addr != ":9090" || cfg.MaxConns != 512 || !cfg.EnableMetric {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	// Multiple invalid options are aggregated cleanly via errors.Join
	_, err = NewServiceConfig(WithAddr(""), WithMaxConns(-5))
	if err == nil {
		t.Fatalf("expected joined validation errors")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected ValidationError in joined chain, got %v", err)
	}
}
