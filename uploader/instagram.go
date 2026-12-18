package uploader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ayuxsys/pkg/must"
	"github.com/tidwall/gjson"
)

type Instagram struct {
	AccountID int
	ApiKey    string
}

func (i Instagram) Upload(videoURL, caption string) (int, error) {
	containerID, err := i.createContainer(videoURL, caption)
	if err != nil {
		return 0, fmt.Errorf("'i.createContainer': %v", err)
	}

	reqData, err := json.Marshal(map[string]int{
		"creation_id": containerID,
	})
	if err != nil {
		return 0, err
	}

	url := i.baseGraphAPIURL() + "/media_publish"
	req := must.Eval(http.NewRequest(http.MethodPost, url, bytes.NewReader(reqData)))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	data := string(
		must.Eval(io.ReadAll(resp.Body)),
	)

	return int(gjson.Get(data, "id").Int()), nil
}

func (i Instagram) createContainer(videoURL, caption string) (int, error) {
	url := i.baseGraphAPIURL() + "/media"

	reqData, err := json.Marshal(map[string]string{
		"media_type": "REELS",
		"video_url":  videoURL,
		"caption":    caption,
	})

	if err != nil {
		return 0, err
	}

	req := must.Eval(http.NewRequest(http.MethodPost, url, bytes.NewReader(reqData)))
	req.Header = i.header()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body := string(
		must.Eval(
			io.ReadAll(resp.Body),
		),
	)

	return int(gjson.Get(body, "id").Int()), nil
}

func (i Instagram) baseGraphAPIURL() string {
	return fmt.Sprintf(
		"https://graph.facebook.com/v27.0/%d/media_publish",
		i.AccountID,
	)
}

func (i Instagram) header() http.Header {
	return http.Header{
		"Authorization": []string{"Bearer " + i.ApiKey},
		"Content-Type":  []string{"application/json"},
	}
}
