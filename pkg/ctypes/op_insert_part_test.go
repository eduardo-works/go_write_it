package ctypes

import (
	"path/filepath"
	"testing"
)

func TestOpInsertPartIsSplit(t *testing.T) {
	tests := []struct {
		name         string
		manuscriptID int64
		want         bool
	}{
		{
			name:         "simple insertion",
			manuscriptID: 0,
			want:         false,
		},
		{
			name:         "split insertion",
			manuscriptID: 15,
			want:         true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := OpInsertPart{
				ManuscriptID: tt.manuscriptID,
			}

			if got := o.IsSplit(); got != tt.want {
				t.Errorf("IsSplit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOpInsertPartReferencePart(t *testing.T) {
	o := OpInsertPart{
		Part: 4,
	}

	if got := o.ReferencePart(); got != 3 {
		t.Errorf("ReferencePart() = %d, want 3", got)
	}
}

func TestOpInsertPartRenameReferencePart(t *testing.T) {
	o := OpInsertPartRename{
		Manuscript: Manuscript{
			Part: 5,
		},
	}

	if got := o.ReferencePart(); got != 5 {
		t.Errorf("ReferencePart() = %d, want 5", got)
	}
}

func TestOpInsertPartRenameReferenceIndex(t *testing.T) {
	o := OpInsertPartRename{
		Manuscript: Manuscript{
			Index: 30,
		},
	}

	if got := o.ReferenceIndex(); got != 30 {
		t.Errorf("ReferenceIndex() = %d, want 30", got)
	}
}

func TestOpInsertPartRenameToManuscript(t *testing.T) {
	root := "/data/fringe/walter/onde-andou-cavalo"

	tests := []struct {
		name          string
		operation     OpInsertPart
		originalPart  int
		originalIndex int
		originalCtx   string
		originalName  string
		targetPart    int
		targetIndex   int
		targetCtx     string
		targetName    string
	}{
		{
			name: "simple insertion",
			operation: OpInsertPart{
				Part: 2,
			},
			originalPart:  2,
			originalIndex: 20,
			originalCtx:   "parte_02",
			originalName:  "p02_i0020_v05_dedicatoria.md",
			targetPart:    3,
			targetIndex:   20,
			targetCtx:     "parte_03",
			targetName:    "p03_i0020_v05_dedicatoria.md",
		},
		{
			name: "split and transfer manuscript",
			operation: OpInsertPart{
				ManuscriptID: 10,
				Part:         2,
			},
			originalPart:  1,
			originalIndex: 20,
			originalCtx:   "parte_01",
			originalName:  "p01_i0020_v05_dedicatoria.md",
			targetPart:    3,
			targetIndex:   10,
			targetCtx:     "parte_03",
			targetName:    "p03_i0010_v05_dedicatoria.md",
		},
		{
			name: "split and shift subsequent part",
			operation: OpInsertPart{
				ManuscriptID: 10,
				Part:         2,
			},
			originalPart:  4,
			originalIndex: 20,
			originalCtx:   "parte_04",
			originalName:  "p04_i0020_v05_dedicatoria.md",
			targetPart:    6,
			targetIndex:   20,
			targetCtx:     "parte_06",
			targetName:    "p06_i0020_v05_dedicatoria.md",
		},
		{
			name: "simple insertion reaching part 99",
			operation: OpInsertPart{
				Part: 97,
			},
			originalPart:  98,
			originalIndex: 20,
			originalCtx:   "parte_98",
			originalName:  "p98_i0020_v05_dedicatoria.md",
			targetPart:    99,
			targetIndex:   20,
			targetCtx:     "parte_99",
			targetName:    "p99_i0020_v05_dedicatoria.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := Manuscript{
				ID:         42,
				RootFolder: root,
				Title:      "Dedicatória",
				Slug:       "dedicatoria",
				Part:       tt.originalPart,
				Index:      tt.originalIndex,
				Version:    5,
				Context:    tt.originalCtx,
				BaseName:   tt.originalName,
				CreatedAt:  "2026-01-01",
				UpdatedAt:  "2026-02-01",
				ContextFolder: filepath.Join(
					root,
					tt.originalCtx,
				),
				RelativePath: filepath.Join(
					tt.originalCtx,
					tt.originalName,
				),
				FullPath: filepath.Join(
					root,
					tt.originalCtx,
					tt.originalName,
				),
			}

			o := OpInsertPartRename{
				ID:           1,
				OperationID:  2,
				Operation:    tt.operation,
				ManuscriptID: original.ID,
				Manuscript:   original,
				Part:         tt.targetPart,
				Index:        tt.targetIndex,
			}

			want := original

			want.Part = tt.targetPart
			want.Index = tt.targetIndex
			want.Context = tt.targetCtx
			want.BaseName = tt.targetName

			want.ContextFolder = filepath.Join(
				root,
				tt.targetCtx,
			)

			want.RelativePath = filepath.Join(
				tt.targetCtx,
				tt.targetName,
			)

			want.FullPath = filepath.Join(
				root,
				tt.targetCtx,
				tt.targetName,
			)

			got := o.ToManuscript()

			if got != want {
				t.Errorf(
					"ToManuscript() mismatch:\ngot:  %+v\nwant: %+v",
					got,
					want,
				)
			}

			if o.Manuscript != original {
				t.Error("ToManuscript() modified the original manuscript")
			}
		})
	}
}
