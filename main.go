package main

import (
	"net/http"
	"os"
	"time"

	"github.com/ayuxsys/apod/llm"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/spf13/pflag"
)

var (
	tmpDir         = os.TempDir()
	cleanFiles     = false
	video          = "apod-*.mp4"
	requestTimeout = 10 * 60
	ffmpegPreset   = "fast"
	tags           string
	disableUpload  bool
)

func init() {
	initEnv()
	args := os.Args
	if len(args) > 1 && args[1] == "init" {
		preloadOAuthTokens()
		os.Exit(0)
	}

	parseFlags()
}

func main() {
	log.EnableTimeStamps()
	http.DefaultClient.Timeout = time.Duration(requestTimeout) * time.Second

	output := deferOutput()
	defer output.clean()
	os.MkdirAll(tmpDir, 0755)

	apod := fetchLatestAPOD(nasaAPIKey)
	apod.DownloadImage(output.image)

	cf := llm.NewCFClient(cfwAccountID, cfwAPIKey)
	transcription, err := llm.Transcribe(cf, apod.Explanation)
	if err != nil {
		log.Err.Panicf("'llm.Transcribe': %v", err)
	}

	file.MustWrite(output.audio, transcription.Audio)
	file.MustWrite(output.subtitles, []byte(transcription.Subtitles))

	output.createVideo(FFMPEGPresetFromString(ffmpegPreset))
	if !disableUpload {
		output.upload(apod)
	}
}

func parseFlags() {
	pflag.StringVarP(&tmpDir, "tmp-dir", "d", tmpDir, "directory to use for storing files")
	pflag.BoolVarP(&cleanFiles, "clean", "c", cleanFiles, "clean temporarily generated files when generating video")
	pflag.StringVarP(&video, "video", "o", video, "path to the video output file")
	pflag.IntVarP(&requestTimeout, "timeout", "t", requestTimeout, "request timeout in seconds")
	pflag.StringVar(&ffmpegPreset, "ffmpeg-preset", ffmpegPreset, "ffmpeg preset to use while generating videos (slow, fast)")
	pflag.StringVar(&tags, "tags", "", "comma seperated tags to use while posting to social media platforms (example: 'nasa,astro'. use - for none)")
	pflag.BoolVar(&disableUpload, "no-upload", false, "disable all uploads")
	pflag.Parse()
}
