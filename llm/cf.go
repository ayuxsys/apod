package llm

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ayuxsys/pkg/must"
	"github.com/tidwall/gjson"
)

// CloudFlare is CloudFlare worker AI API client
//
// https://developers.cloudflare.com/workers-ai/models/
type CloudFlare struct {
	AccountID string
	APIKey    string
}

func NewCFClient(accountID, apiKey string) *CloudFlare {
	return &CloudFlare{
		AccountID: accountID,
		APIKey:    apiKey,
	}
}

func (c *CloudFlare) name() string {
	return "cloudflare worker AI"
}

// SpeechToSubtitles converts an audio bytes to vtt subtitles
func (c *CloudFlare) SpeechToSubtitles(audio []byte) (string, error) {
	return c.WhisperLarge(audio)
}

// TextToSpeech converts a text to audio bytes
func (c *CloudFlare) TextToSpeech(text string) ([]byte, error) {
	return c.DeepGramAuraTTS(text)
}

func (c *CloudFlare) WhisperLarge(audio []byte) (string, error) {
	//	speakers := []string{"luna", "hermes", "iris"}
	url := c.baseAPIURL() + "/@cf/openai/whisper-large-v3-turbo"
	b64AudioURL := "data:audio/mpeg;base64," + base64.StdEncoding.EncodeToString(audio)

	reqData := must.Eval(json.Marshal(
		map[string]string{
			"speaker":  "hermes",
			"audio":    b64AudioURL,
			"language": "en",
		},
	))

	req := must.Eval(http.NewRequest(http.MethodPost, url, bytes.NewReader(reqData)))
	req.Header = c.authHeader()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	data := string(must.Eval(io.ReadAll(resp.Body)))

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("%w: body=%q", ErrInvalidStatusCode, data)
	}

	return gjson.Get(data, "result.vtt").String(), nil
}

func (c *CloudFlare) DeepGramAuraTTS(text string) ([]byte, error) {
	url := c.baseAPIURL() + "/@cf/deepgram/aura-2-en"

	reqData := must.Eval(json.Marshal(
		map[string]string{
			"text": text,
		}))

	req := must.Eval(http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewReader(reqData),
	))

	req.Header = c.authHeader()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data := must.Eval(io.ReadAll(resp.Body))

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%w: body=%q", ErrInvalidStatusCode, string(data))
	}

	return data, nil
}

func (c *CloudFlare) authHeader() http.Header {
	return http.Header{
		"Authorization": []string{"Bearer " + c.APIKey},
		"Content-Type":  []string{"application/json"},
	}
}

func (c *CloudFlare) baseAPIURL() string {
	return fmt.Sprintf(
		"https://api.cloudflare.com/client/v4/accounts/%s/ai/run",
		c.AccountID,
	)
}
