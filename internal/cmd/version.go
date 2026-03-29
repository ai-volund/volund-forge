package cmd

import (
	"fmt"
	"strconv"
	"strings"
)

// SemVer represents a parsed semantic version.
type SemVer struct {
	Major      int
	Minor      int
	Patch      int
	PreRelease string // everything after the hyphen (e.g., "beta.1")
}

// ParseSemVer parses a version string like "1.2.3" or "1.0.0-beta.1".
func ParseSemVer(s string) (*SemVer, error) {
	// Strip leading 'v' if present.
	s = strings.TrimPrefix(s, "v")

	parts := strings.SplitN(s, "-", 2)
	core := parts[0]
	pre := ""
	if len(parts) > 1 {
		pre = parts[1]
	}

	nums := strings.Split(core, ".")
	if len(nums) != 3 {
		return nil, fmt.Errorf("version %q must have 3 numeric parts (MAJOR.MINOR.PATCH)", s)
	}

	major, err := strconv.Atoi(nums[0])
	if err != nil {
		return nil, fmt.Errorf("invalid major version: %w", err)
	}
	minor, err := strconv.Atoi(nums[1])
	if err != nil {
		return nil, fmt.Errorf("invalid minor version: %w", err)
	}
	patch, err := strconv.Atoi(nums[2])
	if err != nil {
		return nil, fmt.Errorf("invalid patch version: %w", err)
	}

	return &SemVer{
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		PreRelease: pre,
	}, nil
}

// String returns the canonical version string.
func (v *SemVer) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.PreRelease != "" {
		s += "-" + v.PreRelease
	}
	return s
}

// Compare returns -1, 0, or 1 if v is less than, equal to, or greater than other.
// Pre-release versions have lower precedence than the same version without.
func (v *SemVer) Compare(other *SemVer) int {
	if v.Major != other.Major {
		return intCmp(v.Major, other.Major)
	}
	if v.Minor != other.Minor {
		return intCmp(v.Minor, other.Minor)
	}
	if v.Patch != other.Patch {
		return intCmp(v.Patch, other.Patch)
	}
	// Pre-release: empty > any pre-release string.
	if v.PreRelease == "" && other.PreRelease != "" {
		return 1
	}
	if v.PreRelease != "" && other.PreRelease == "" {
		return -1
	}
	return strings.Compare(v.PreRelease, other.PreRelease)
}

// IsBreaking returns true if the update from v to other is a breaking change
// (major version bump).
func (v *SemVer) IsBreaking(other *SemVer) bool {
	return other.Major > v.Major
}

// IsCompatible returns true if other satisfies the ^v constraint
// (same major, >= minor.patch).
func (v *SemVer) IsCompatible(other *SemVer) bool {
	if v.Major != other.Major {
		return false
	}
	if other.Minor < v.Minor {
		return false
	}
	if other.Minor == v.Minor && other.Patch < v.Patch {
		return false
	}
	return true
}

func intCmp(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
