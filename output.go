package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/shell"
)

type output struct {
	apod      string
	image     string
	video     string
	audio     string
	subtitles string
}

func (o output) createVideo(ffmpegPreset FFMPEGPreset) {
	shell := shell.Shell{Name: "ffmpeg"}

	var stderr bytes.Buffer
	shell.Stderr = &stderr
	shell.Stdout = os.Stdout

	if err := shell.Execute(o.assembleFFMPEGArgs(ffmpegPreset)...); err != nil {
		log.Err.Fatalf("%v: stderr=%q", err, stderr.String())
	}

	log.OK.Printf("created video. path=%q", o.video)
}

func deferOutput() output {
	identifier := strconv.Itoa(int(time.Now().Unix()))
	randFile := func(f string) string {
		return strings.Replace(f, "*", identifier, 1)
	}
	return output{
		apod:      randFile(filepath.Join(tmpDir, "apod-data-*.json")),
		image:     randFile(filepath.Join(tmpDir, "apod-image-*.jpg")),
		video:     randFile(video),
		audio:     randFile(filepath.Join(tmpDir, "apod-audio-*.mp3")),
		subtitles: randFile(filepath.Join(tmpDir, "apod-subtitles-*.vtt")),
	}
}

func (o output) clean() {
	if cleanFiles {
		log.Info.Println("cleaning up temporary files...")
		for _, file := range []string{o.image, o.audio, o.subtitles, o.video} {
			if err := os.Remove(file); err != nil {
				if !os.IsNotExist(err) {
					log.Err.Printf("error while cleaning up: %v", err)
				}
			}
		}
		return
	}
	log.Info.Println("skipped cleaning temporary files. use --clean to enable")
}
