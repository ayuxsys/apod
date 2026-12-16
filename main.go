package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ayuxsys/apod/llm"
	"github.com/ayuxsys/apod/uploader"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
	"google.golang.org/api/youtube/v3"
)

var (
	tmpDir     = os.TempDir()
	cleanFiles = false
)

type output struct {
	apod      string
	image     string
	video     string
	audio     string
	subtitles string
}

func init() {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}
}

func main() {
	parseFlags()

	output := deferOutput()
	defer output.clean()
	os.MkdirAll(tmpDir, 0755)

	nasaAPIKey := os.Getenv("NASA_API_KEY")
	cfwAccountID := os.Getenv("CFW_ACCOUNT_ID")
	cfwAPIKey := os.Getenv("CFW_API_KEY")

	apod := FetchLatestAPOD(nasaAPIKey)
	apod.DownloadImage(output.image)

	cf := llm.NewCFClient(cfwAccountID, cfwAPIKey)
	transcription, err := llm.Transcribe(cf, apod.Explanation)
	if err != nil {
		log.Err.Fatalf("'llm.Transcribe': %v", err)
	}

	file.MustWrite(output.audio, transcription.Audio)
	file.MustWrite(output.subtitles, []byte(transcription.Subtitles))

	output.upload(apod)
}

func (o output) upload(apod APOD) {
	ytCreds := os.Getenv("YOUTUBE_OAUTH_CREDS")
	if ytCreds != "" {
		yt := uploader.Youtube{CredsJSON: ytCreds}
		err := yt.Upload(
			uploader.YouTubeVideo{
				Path: o.video,
				MetaData: uploader.YoutubeMetaData{
					VideoSnippet: &youtube.VideoSnippet{
						Title:       apod.Title,
						Description: apod.CreateDescription(),
						CategoryId:  "22",
						Tags:        apod.Tags(),
					},
					VideoStatus: &youtube.VideoStatus{
						PrivacyStatus: "public",
					},
				},
			},
		)
		if err != nil {
			log.Err.Printf("upload %q to youtube: %v", o.video, err)
		}
	}
}

func deferOutput() output {
	identifier := strconv.Itoa(int(time.Now().Unix()))
	randFile := func(f string) string {
		return strings.Replace(f, "*", identifier, 1)
	}
	return output{
		apod:      randFile(filepath.Join(tmpDir, "apod-data-*.json")),
		image:     randFile(filepath.Join(tmpDir, "apod-image-*.jpg")),
		video:     randFile(filepath.Join(tmpDir, "apod-video-*.mp4")),
		audio:     randFile(filepath.Join(tmpDir, "apod-audio-*.mp3")),
		subtitles: randFile(filepath.Join(tmpDir, "apod-subtitles-*.vtt")),
	}
}

func (o output) clean() {
	if cleanFiles {
		log.Info.Println("cleaning up...")
		for _, file := range []string{o.apod, o.image, o.video, o.audio, o.subtitles} {
			if err := os.Remove(file); err != nil {
				log.Err.Fatalf("failed to remove file: %v", err)
			}
		}
	}
}

func parseFlags() {
	pflag.StringVarP(&tmpDir, "tmp-dir", "d", tmpDir, "directory to use for storing files")
	pflag.BoolVarP(&cleanFiles, "clean", "c", cleanFiles, "clean temporarily generated files when generating video")
	pflag.Parse()
}
