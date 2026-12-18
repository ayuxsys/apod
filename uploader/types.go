package uploader

import "io"

type File struct {
	Name     string
	Reader   io.Reader
	MimeType string
}
