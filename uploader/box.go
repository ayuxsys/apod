package uploader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ayuxsys/pkg/must"
	"github.com/tidwall/gjson"
)

type Box struct {
	DevKey string
}

var BoxFolderID = 1

func (b Box) Upload(path string, data []byte) (string, error) {
	name := filepath.Base(path)
	fileInfo := must.Eval(
		json.Marshal(map[string]any{
			"name":   name,
			"parent": fmt.Sprintf(`{"id": %d}`, BoxFolderID),
		}),
	)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("attributes", string(fileInfo))

	file := must.Eval(os.Open(path))
	defer file.Close()

	part := must.Eval(writer.CreateFormFile("file", name))
	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}

	req := must.Eval(http.NewRequest(http.MethodPost, "https://upload.box.com/api/2.0/files/content", body))
	req.Header = b.authHeader()
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respData := must.Eval(io.ReadAll(resp.Body))
	uploadID := gjson.Get(string(respData), "entries.0.id").Int()

	return fmt.Sprintf(
		"https://api.box.com/2.0/files/%d/content", uploadID,
	), nil
}

func (b Box) authHeader() http.Header {
	return http.Header{
		"Authorization": []string{"Bearer " + b.DevKey},
	}
}
