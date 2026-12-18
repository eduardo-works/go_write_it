package ctypes

import (
	"fmt"
	"path/filepath"
	"strings"
)

// IsSplit reports whether the operation splits an existing part.
func (o OpInsertPart) IsSplit() bool {
	return o.ManuscriptID > 0
}

// ReferencePart returns the original part selected for insertion.
func (o OpInsertPart) ReferencePart() int {
	return o.Part - 1
}

// ReferencePart returns the original part of the manuscript.
func (o OpInsertPartRename) ReferencePart() int {
	return o.Manuscript.Part
}

// ReferenceIndex returns the original index of the manuscript.
func (o OpInsertPartRename) ReferenceIndex() int {
	return o.Manuscript.Index
}

// Context returns the context name of the newly inserted part.
func (o OpInsertPart) Context() string {
	return filepath.Base(o.ContextFolder)
}

// ReferenceContext returns the context name of the original part.
func (o OpInsertPart) ReferenceContext() string {
	return fmt.Sprintf("parte_%02d", o.ReferencePart())
}

// ReferenceContextFolder returns the path of the original part folder.
func (o OpInsertPart) ReferenceContextFolder() string {
	return filepath.Join(
		filepath.Dir(o.ContextFolder),
		o.ReferenceContext(),
	)
}

// ToManuscript converts a rename operation into an updated manuscript.
func (o OpInsertPartRename) ToManuscript() Manuscript {
	m := o.Manuscript

	oldPrefix := fmt.Sprintf(
		"p%02d_i%04d_",
		m.Part,
		m.Index,
	)

	m.Index = o.Index

	if !o.Operation.IsSplit() {
		m.Part++
	} else if m.Part == o.Operation.ReferencePart() {
		m.Part = o.Operation.Part + 1
	} else {
		m.Part += 2
	}

	newPrefix := fmt.Sprintf(
		"p%02d_i%04d_",
		m.Part,
		m.Index,
	)

	m.BaseName = strings.Replace(
		m.BaseName,
		oldPrefix,
		newPrefix,
		1,
	)

	m.Context = fmt.Sprintf("parte_%02d", m.Part)
	m.ContextFolder = filepath.Join(m.RootFolder, m.Context)
	m.RelativePath = filepath.Join(m.Context, m.BaseName)
	m.FullPath = filepath.Join(m.ContextFolder, m.BaseName)

	return m
}

// ToOpInsertPart converts the parsed reference data into a part
// insertion operation, calculating the destination context folder
// and leaving manuscript-related fields unset.
func (o OpPartInsertParse) ToOpInsertPart() OpInsertPart {
	context := fmt.Sprintf("parte_%02d", o.Part)

	return OpInsertPart{
		Part: o.Part,
		ContextFolder: filepath.Join(
			filepath.Dir(o.ContextFolder),
			context,
		),
	}
}
