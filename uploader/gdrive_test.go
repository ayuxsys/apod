package uploader

import (
	"os"
	"strings"
	"testing"

	"github.com/ayuxsys/pkg/must"
	"github.com/stretchr/testify/require"
)

var mockFile = File{
	Name:     "test.txt",
	Reader:   strings.NewReader("test file"),
	MimeType: "text/plain",
}

func TestUploadGrive(t *testing.T) {
	url, err := UploadGoogleDrive(mockFile, "client_secret.json")
	require.NoError(t, err)
	t.Log(url)
}

func TestUploadGdriveVideo(t *testing.T) {
	f := must.Eval(os.Open("video.mp4"))
	defer f.Close()

	file := File{
		Name:     "video.mp4",
		Reader:   f,
		MimeType: "video/mp4",
	}

	url, err := UploadGoogleDrive(file, "client_secret.json")
	require.NoError(t, err)
	t.Log(url)
}
