package uploader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func GoogleTokenSourceFromCredentials(credsFile, tokensFile string, scopes ...string) (oauth2.TokenSource, error) {
	ctx := context.Background()
	cfg, err := googleOAuthConfigFromCredentials(credsFile, scopes...)
	if err != nil {
		return nil, fmt.Errorf("'googleOAuthConfigFromCredentials': %v", err)
	}

	// try loading an existing token.
	tok, err := loadToken(tokensFile)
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

		log.Info.Printf("fetching oauth token. scope(s)=%q", strings.Join(scopes, ","))
		log.Info.Println("Open this URL in your browser:\n", authURL)

		code := oauthListenCode(":" + must.Eval(
			url.Parse(cfg.RedirectURL)).Port(),
		)

		tok, err = cfg.Exchange(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("exchange token: %w", err)
		}

		if err := saveToken(tokensFile, tok); err != nil {
			return nil, fmt.Errorf("save token: %w", err)
		}
	}

	// return a token source that automatically refreshes expired tokens.
	ts := cfg.TokenSource(ctx, tok)

	return ts, nil
}

func googleOAuthConfigFromCredentials(credsFile string, scopes ...string) (*oauth2.Config, error) {
	data, err := os.ReadFile(credsFile)
	if err != nil {
		return &oauth2.Config{}, fmt.Errorf("read oauth2 client secret: %v", err)
	}
	cfg, err := google.ConfigFromJSON(data, scopes...)
	if err != nil {
		return &oauth2.Config{}, fmt.Errorf("'google.ConfigFromJSON': %v", err)
	}
	if cfg.RedirectURL == "" {
		cfg.RedirectURL = "http://localhost:8080"
	}
	return cfg, nil
}

func oauthListenCode(addr string) string {
	codeChan := make(chan string)

	srv := &http.Server{
		Addr: addr,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			codeChan <- r.URL.Query().Get("code")
		}),
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Err.Fatal(err)
		}
	}()

	code := <-codeChan

	if err := srv.Shutdown(context.Background()); err != nil {
		log.Err.Fatal(err)
	}

	return code
}
