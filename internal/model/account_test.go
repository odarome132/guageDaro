package model

import "testing"

func TestThresholdsEqualBoundary(t *testing.T) {
	t.Parallel()
	base := Thresholds{Low: 0, Medium: 128, High: 255}
	if got := base.Equal(Thresholds{Low: 0, Medium: 128, High: 254}); got {
		t.Fatalf("%+v.Equal(%+v) = true, want false when a tier differs at the range boundary", base, Thresholds{Low: 0, Medium: 128, High: 254})
	}
	same := Thresholds{Low: 0, Medium: 128, High: 255}
	if !base.Equal(same) {
		t.Fatalf("%+v.Equal(%+v) = false, want true", base, same)
	}
}

func TestValidThresholdBoundary(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		v    int
		want bool
	}{
		{"below zero", -1, false},
		{"lowest in range", 0, true},
		{"inside the range", 128, true},
		{"highest in range", 255, true},
		{"above 255", 256, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := validThreshold(tt.v); got != tt.want {
				t.Fatalf("validThreshold(%d) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

func TestFlagsValidBoundary(t *testing.T) {
	t.Parallel()
	// Valid is documented as true for every combination, so the zero value and
	// the all-set value are the two boundary inputs it must accept.
	if !(Flags{}).Valid() {
		t.Fatal("zero Flags.Valid() = false, want true")
	}
	all := Flags{AuthRequired: true, AuthRevocable: true, AuthImmutable: true, ClawbackEnabled: true}
	if !all.Valid() {
		t.Fatalf("%+v.Valid() = false, want true", all)
	}
}

func TestFlagsEqualBoundary(t *testing.T) {
	t.Parallel()
	if (Flags{}).Equal(Flags{AuthRequired: true}) {
		t.Fatal("zero Flags equals a single-flag Flags, want false")
	}
	all := Flags{AuthRequired: true, AuthRevocable: true, AuthImmutable: true, ClawbackEnabled: true}
	if !all.Equal(Flags{AuthRequired: true, AuthRevocable: true, AuthImmutable: true, ClawbackEnabled: true}) {
		t.Fatal("identical all-set Flags are not equal, want true")
	}
}
