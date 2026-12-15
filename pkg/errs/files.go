package errs

import "errors"

var (
	ErrFileManuscript = errors.New("failed to write manuscript")
	ErrFileMaster     = errors.New("failed to write master")
	ErrFileProject    = errors.New("failed to write .writeit")
	ErrFileRead       = errors.New("failed to read file")
	ErrFileRemove     = errors.New("failed to remove file")
	ErrFileWrite      = errors.New("failed to create file")
	ErrFolderCreate   = errors.New("failed to create folder")
	ErrFolderDelete   = errors.New("failed to delete folder")
)
