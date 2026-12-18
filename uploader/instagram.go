package uploader

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"github.com/tidwall/gjson"
)

type Instagram struct {
	AccountID int
	ApiKey    string
}

var (
	IGMediaNotReadyErr = errors.New("The media is not ready to be published.")

	// IGPollInterval is the poll internval in seconds when publishing a container (default: 30 seconds)
	IGPollInterval = 30

	// IGTimeout is the timeout in seconds after which the instagram upload fails and timesout (default: 10 minutes)
	IGTimeout = 10 * 60
)

func (i Instagram) Upload(videoURL, caption string) error {
	log.Info.Printf("uploading to instagram. video=%q", videoURL)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(IGTimeout)*time.Second,
	)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- i.upload(videoURL, caption)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (i Instagram) upload(videoURL, caption string) error {
	containerID, err := i.createContainer(videoURL, caption)
	if err != nil {
		return fmt.Errorf("'i.createContainer': %v", err)
	}

	log.Info.Printf("created container. id=%d", containerID)

poll:
	for {
		time.Sleep(time.Duration(IGPollInterval) * time.Second)

		err := i.publishContainer(containerID)

		switch err {
		case nil:
			break poll
		case IGMediaNotReadyErr:
			log.Err.Println(err.Error())
		default:
			return err
		}
	}

	return nil
}

func (i Instagram) publishContainer(id int) error {
	reqData := must.Eval(
		json.Marshal(map[string]int{
			"creation_id": id,
		}),
	)

	req := must.Eval(
		http.NewRequest(
			http.MethodPost,
			i.baseGraphAPIURL()+"/media_publish",
			bytes.NewReader(reqData),
		),
	)
	req.Header = i.header()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respData := string(
		must.Eval(io.ReadAll(resp.Body)),
	)

	postID := int(gjson.Get(respData, "id").Int())

	if postID == 0 {
		if int(gjson.Get(respData, "error.code").Int()) == 9007 {
			return IGMediaNotReadyErr
		} else {
			return fmt.Errorf("unable to get post id from response: %s", respData)
		}
	}

	log.Info.Printf("created post. id=%d", postID)

	return nil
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
		"https://graph.facebook.com/v27.0/%d",
		i.AccountID,
	)
}

func (i Instagram) header() http.Header {
	return http.Header{
		"Authorization": []string{"Bearer " + i.ApiKey},
		"Content-Type":  []string{"application/json"},
	}
}
