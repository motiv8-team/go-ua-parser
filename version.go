package uax

import "strings"

// splitVersion splits "major.minor.patch..." into its first three components.
func splitVersion(v string) (major, minor, patch string) {
	major, v, _ = strings.Cut(v, ".")
	minor, v, _ = strings.Cut(v, ".")
	patch, _, _ = strings.Cut(v, ".")
	return major, minor, patch
}

// majorVersion returns the major component of a version string.
func majorVersion(v string) string {
	if i := strings.IndexByte(v, '.'); i >= 0 {
		return v[:i]
	}
	return v
}
