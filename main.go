package main

import (
	"os"

	"github.com/ayuxsys/apod/llm"
	"github.com/ayuxsys/pkg/file"
	"github.com/ayuxsys/pkg/log"
	"github.com/spf13/pflag"
)

var (
	tmpDir     = os.TempDir()
	cleanFiles = false
	video      = "apod-*.mp4"
)

func main() {
	parseFlags()
	log.EnableTimeStamps()

	output := deferOutput()
	defer output.clean()
	os.MkdirAll(tmpDir, 0755)

	apod := fetchLatestAPOD(nasaAPIKey)
	apod.DownloadImage(output.image)

	cf := llm.NewCFClient(cfwAccountID, cfwAPIKey)
	transcription, err := llm.Transcribe(cf, apod.Explanation)
	if err != nil {
		log.Err.Fatalf("'llm.Transcribe': %v", err)
	}

	file.MustWrite(output.audio, transcription.Audio)
	file.MustWrite(output.subtitles, []byte(transcription.Subtitles))

	output.createVideo()
	output.upload(apod)
}

func parseFlags() {
	pflag.StringVarP(&tmpDir, "tmp-dir", "d", tmpDir, "directory to use for storing files")
	pflag.BoolVarP(&cleanFiles, "clean", "c", cleanFiles, "clean temporarily generated files when generating video")
	pflag.StringVarP(&video, "video", "o", video, "path to the video output file")
	pflag.Parse()
}
