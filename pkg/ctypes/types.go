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

type OpVerManuscript struct {
	OpID         int64  `db:"id"`
	ManuscriptID int64  `db:"manuscript_id"`
	Title        string `db:"title"`
}
