package cmd

import (
	"testing"
)

func TestParseSemVer(t *testing.T) {
	tests := []struct {
		input   string
		major   int
		minor   int
		patch   int
		pre     string
		wantErr bool
	}{
		{"1.0.0", 1, 0, 0, "", false},
		{"0.1.0", 0, 1, 0, "", false},
		{"2.3.4", 2, 3, 4, "", false},
		{"1.0.0-beta.1", 1, 0, 0, "beta.1", false},
		{"1.0.0-rc1", 1, 0, 0, "rc1", false},
		{"v1.0.0", 1, 0, 0, "", false}, // strip leading v
		{"1.0", 0, 0, 0, "", true},     // missing patch
		{"abc", 0, 0, 0, "", true},      // not a version
		{"1.2.x", 0, 0, 0, "", true},   // non-numeric
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			v, err := ParseSemVer(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.input, err)
			}
			if v.Major != tt.major || v.Minor != tt.minor || v.Patch != tt.patch {
				t.Errorf("got %d.%d.%d, want %d.%d.%d", v.Major, v.Minor, v.Patch, tt.major, tt.minor, tt.patch)
			}
			if v.PreRelease != tt.pre {
				t.Errorf("pre-release = %q, want %q", v.PreRelease, tt.pre)
			}
		})
	}
}

func TestSemVerString(t *testing.T) {
	v := &SemVer{Major: 1, Minor: 2, Patch: 3}
	if got := v.String(); got != "1.2.3" {
		t.Errorf("got %q, want 1.2.3", got)
	}

	v2 := &SemVer{Major: 1, Minor: 0, Patch: 0, PreRelease: "beta.1"}
	if got := v2.String(); got != "1.0.0-beta.1" {
		t.Errorf("got %q, want 1.0.0-beta.1", got)
	}
}

func TestSemVerCompare(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.0", 0},
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.0.0", 1},
		{"1.0.0", "1.1.0", -1},
		{"1.1.0", "1.0.0", 1},
		{"1.0.0", "1.0.1", -1},
		{"1.0.1", "1.0.0", 1},
		// Pre-release has lower precedence.
		{"1.0.0-beta", "1.0.0", -1},
		{"1.0.0", "1.0.0-beta", 1},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-beta", "1.0.0-alpha", 1},
	}

	for _, tt := range tests {
		t.Run(tt.a+"_vs_"+tt.b, func(t *testing.T) {
			a, _ := ParseSemVer(tt.a)
			b, _ := ParseSemVer(tt.b)
			got := a.Compare(b)
			if got != tt.want {
				t.Errorf("Compare(%s, %s) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSemVerIsBreaking(t *testing.T) {
	tests := []struct {
		from, to string
		breaking bool
	}{
		{"1.0.0", "1.1.0", false},  // minor bump
		{"1.0.0", "1.0.1", false},  // patch bump
		{"1.0.0", "2.0.0", true},   // major bump
		{"1.5.3", "2.0.0", true},   // major bump
		{"2.0.0", "2.0.0", false},  // same version
		{"2.0.0", "1.0.0", false},  // downgrade (not breaking)
	}

	for _, tt := range tests {
		t.Run(tt.from+"_to_"+tt.to, func(t *testing.T) {
			from, _ := ParseSemVer(tt.from)
			to, _ := ParseSemVer(tt.to)
			if got := from.IsBreaking(to); got != tt.breaking {
				t.Errorf("IsBreaking(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.breaking)
			}
		})
	}
}

func TestSemVerIsCompatible(t *testing.T) {
	tests := []struct {
		base, candidate string
		compatible      bool
	}{
		{"1.0.0", "1.0.0", true},   // exact match
		{"1.0.0", "1.0.1", true},   // patch bump
		{"1.0.0", "1.1.0", true},   // minor bump
		{"1.0.0", "1.5.3", true},   // higher minor+patch
		{"1.2.0", "1.1.0", false},  // lower minor
		{"1.2.3", "1.2.2", false},  // lower patch
		{"1.0.0", "2.0.0", false},  // different major
		{"2.0.0", "1.0.0", false},  // different major
	}

	for _, tt := range tests {
		t.Run(tt.base+"_^_"+tt.candidate, func(t *testing.T) {
			base, _ := ParseSemVer(tt.base)
			candidate, _ := ParseSemVer(tt.candidate)
			if got := base.IsCompatible(candidate); got != tt.compatible {
				t.Errorf("IsCompatible(%s, %s) = %v, want %v", tt.base, tt.candidate, got, tt.compatible)
			}
		})
	}
}
