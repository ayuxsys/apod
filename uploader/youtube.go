package uploader

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

type Youtube struct {
	ctx context.Context

	// CredsJSON is the path to google oauth 2.0 client credentials file
	CredsJSON string
}

type YouTubeVideo struct {
	Path     string
	MetaData YoutubeMetaData
}

type YoutubeMetaData struct {
	*youtube.VideoSnippet
	*youtube.VideoStatus
}

func (y Youtube) Upload(video YouTubeVideo) error {
	y.ctx = context.Background()

	token, err := YTGetTokenSource(y.CredsJSON)
	if err != nil {
		return fmt.Errorf("'getTokenSource': %v", err)
	}

	if err := y.uploadWithToken(token, video); err != nil {
		return fmt.Errorf("'uploadWithToken': %v", err)
	}
	return nil
}

func YTGetTokenSource(credsFile string) (oauth2.TokenSource, error) {
	return GoogleTokenSourceFromCredentials(credsFile, "yt_token.json", youtube.YoutubeUploadScope)
}

func (y Youtube) uploadWithToken(token oauth2.TokenSource, video YouTubeVideo) error {
	yt, err := youtube.NewService(y.ctx, option.WithTokenSource(token))
	if err != nil {
		return err
	}
	file := must.Eval(os.Open(video.Path))
	defer file.Close()

	ytVideo := &youtube.Video{
		Snippet: video.MetaData.VideoSnippet,
		Status:  video.MetaData.VideoStatus,
	}

	call := yt.Videos.Insert(
		[]string{"snippet", "status"},
		ytVideo,
	)

	resp, err := call.Media(file).Do()
	if err != nil {
		return err
	}

	log.OK.Println("uploaded to youtube. video id: ", resp.Id)

	return nil
}

func loadToken(path string) (*oauth2.Token, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var tok oauth2.Token
	if err := json.Unmarshal(b, &tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

func saveToken(path string, tok *oauth2.Token) error {
	b, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}
