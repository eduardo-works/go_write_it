package config

// Configuration represents the application configuration.
type Configuration struct {
	AuthorName  string `json:"author_name"`
	AuthorEmail string `json:"author_email"`
	AuthorPhone string `json:"author_phone"`
}
