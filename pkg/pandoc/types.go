package pandoc

import "github.com/eduardo-works/go_writeit/pkg/ctypes"

// Template identifies an available ODT reference document.
type Template string

type Pandoc struct {
	Path     string
	Project  ctypes.Project
	Template string
	Options  []string
}
