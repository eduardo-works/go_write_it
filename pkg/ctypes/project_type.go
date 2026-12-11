package ctypes

import "strings"

// Trim removes leading and trailing whitespace.
func (p *ProjectType) Trim() {
	*p = ProjectType(strings.TrimSpace(string(*p)))
}

// IsStandalone reports whether the project type is standalone.
func (p ProjectType) IsStandalone() bool {
	return p == PTStandalone
}

// IsChaptered reports whether the project type is chaptered.
func (p ProjectType) IsChaptered() bool {
	return p == PTChaptered
}

// IsParted reports whether the project type is parted.
func (p ProjectType) IsParted() bool {
	return p == PTParted
}

// IsValid reports whether the project type is supported.
func (p ProjectType) IsValid() bool {
	switch p {
	case PTStandalone, PTChaptered, PTParted:
		return true
	default:
		return false
	}
}
