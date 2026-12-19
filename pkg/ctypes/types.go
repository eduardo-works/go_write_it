package ctypes

const (
	LineBreak      = "\n"
	ParagraphBreak = LineBreak + LineBreak
)

type ProjectType string
type RootFolder string

type Project struct {
	ID          int64       `db:"id"`
	RootFolder  RootFolder  `db:"root_folder"`
	Title       string      `db:"title"`
	Slug        string      `db:"slug"`
	ProjectType ProjectType `db:"project_type"`
	Parts       int         `db:"parts"`
	Author      string      `db:"author"`
	Email       string      `db:"email"`
	Phone       string      `db:"phone"`
	CreatedAt   string      `db:"created_at"`
	UpdatedAt   string      `db:"updated_at"`
}

type Manuscript struct {
	ID            int64       `db:"id"`
	RootFolder    string      `db:"root_folder"`
	ContextFolder string      `db:"context_folder"`
	FullPath      string      `db:"full_path"`
	RelativePath  string      `db:"relative_path"`
	BaseName      string      `db:"base_name"`
	Title         string      `db:"title"`
	Slug          string      `db:"slug"`
	ProjectType   ProjectType `db:"project_type"`
	Context       string      `db:"context"`
	Part          int         `db:"part"`
	Index         int         `db:"file_index"`
	Version       int         `db:"version"`
	CreatedAt     string      `db:"created_at"`
	UpdatedAt     string      `db:"updated_at"`
}

type Part struct {
	Folder         string
	Part           int
	Title          string
	Name           string
	Epigraph       string
	EpigraphAuthor string
}

type OpVerManuscript struct {
	OpID         int64  `db:"id"`
	ManuscriptID int64  `db:"manuscript_id"`
	Title        string `db:"title"`
}

type OpInsertManuscript struct {
	ID            int64       `db:"id"`
	ReferenceID   int64       `db:"reference_id"`
	Reference     Manuscript  `db:"-"`
	RootFolder    string      `db:"root_folder"`
	ContextFolder string      `db:"context_folder"`
	FullPath      string      `db:"full_path"`
	RelativePath  string      `db:"relative_path"`
	BaseName      string      `db:"base_name"`
	Title         string      `db:"title"`
	Slug          string      `db:"slug"`
	ProjectType   ProjectType `db:"project_type"`
	Context       string      `db:"context"`
	Part          int         `db:"part"`
	Index         int         `db:"file_index"`
	Version       int         `db:"version"`
}

type OpInsertManuscriptRename struct {
	ID           int64              `db:"id"`
	OperationID  int64              `db:"operation_id"`
	Operation    OpInsertManuscript `db:"-"`
	ManuscriptID int64              `db:"manuscript_id"`
	Manuscript   Manuscript         `db:"-"`
}

type OpPartInsertParse struct {
	IsFolder      bool
	OriginalPath  string
	ContextFolder string
	PartPrevious  int
	Part          int
	Index         int
}

type OpInsertPart struct {
	ID            int64      `db:"id"`
	ManuscriptID  int64      `db:"manuscript_id"`
	Manuscript    Manuscript `db:"-"`
	Part          int        `db:"part"`
	ContextFolder string     `db:"context_folder"`
}

type OpInsertPartRename struct {
	ID           int64        `db:"id"`
	OperationID  int64        `db:"operation_id"`
	Operation    OpInsertPart `db:"-"`
	ManuscriptID int64        `db:"manuscript_id"`
	Manuscript   Manuscript   `db:"-"`
	Part         int          `db:"part"`
	Index        int          `db:"file_index"`
}

// Assemble holds the assembled manuscript content and its statistics.
type Assemble struct {
	Chapters           int
	Words              int
	CharsWithSpaces    int
	CharsWithoutSpaces int
	Assembled          string
}
