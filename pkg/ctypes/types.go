package ctypes

type Project struct {
	ID          int64       `db:"id" json:"-"`
	RootFolder  RootFolder  `db:"root_folder" json:"-"`
	Title       string      `db:"title" json:"title"`
	Slug        string      `db:"slug" json:"slug"`
	ProjectType ProjectType `db:"project_type" json:"project_type"`
	Parts       int         `db:"parts" json:"parts"`
	Author      string      `db:"author" json:"author"`
	Email       string      `db:"email" json:"email"`
	Phone       string      `db:"phone" json:"phone"`
	CreatedAt   string      `db:"created_at" json:"created_at"`
	UpdatedAt   string      `db:"updated_at" json:"updated_at"`
}

type ProjectType string
type RootFolder string
