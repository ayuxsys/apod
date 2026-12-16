package uploader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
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

var (
	YtTokenFile = "./token.json"
)

func (y Youtube) Upload(video YouTubeVideo) error {
	y.ctx = context.Background()

	token, err := YTGetTokenSource(y.ctx, y.CredsJSON)
	if err != nil {
		return fmt.Errorf("'getTokenSource': %v", err)
	}

	if err := y.uploadWithToken(token, video); err != nil {
		return fmt.Errorf("'uploadWithToken': %v", err)
	}
	return nil
}

func YTGetTokenSource(ctx context.Context, credsFile string) (oauth2.TokenSource, error) {
	cfg, err := ytGetOAuthCfg(credsFile)
	if err != nil {
		return nil, fmt.Errorf("'getGoogleOAuthCfg': %v", err)
	}

	// try loading an existing token.
	tok, err := loadToken(YtTokenFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load token: %w", err)
	}

	// if token doesn't exist, perform OAuth authorization.
	if errors.Is(err, os.ErrNotExist) {
		authURL := cfg.AuthCodeURL(
			"state",
			oauth2.AccessTypeOffline,
			oauth2.ApprovalForce,
		)

		fmt.Println("Open this URL in your browser:\n", authURL)
		fmt.Print("Paste authorization code: ")

		var code string
		if _, err := fmt.Scanln(&code); err != nil {
			return nil, fmt.Errorf("read authorization code: %w", err)
		}

		tok, err = cfg.Exchange(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("exchange token: %w", err)
		}

		if err := saveToken(YtTokenFile, tok); err != nil {
			return nil, fmt.Errorf("save token: %w", err)
		}
	}

	// return a token source that automatically refreshes expired tokens.
	ts := cfg.TokenSource(ctx, tok)

	return ts, nil
}

func ytGetOAuthCfg(credsFile string) (*oauth2.Config, error) {
	data, err := os.ReadFile(credsFile)
	if err != nil {
		return &oauth2.Config{}, fmt.Errorf("read oauth2 client secret: %v", err)
	}
	cfg, err := google.ConfigFromJSON(data, youtube.YoutubeUploadScope)
	if err != nil {
		return &oauth2.Config{}, fmt.Errorf("'google.ConfigFromJSON': %v", err)
	}
	if cfg.RedirectURL == "" {
		cfg.RedirectURL = "http://localhost:8080"
	}
	return cfg, nil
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
