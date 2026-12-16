package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ayuxsys/apod/uploader"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/shell"
	"google.golang.org/api/youtube/v3"
)

type output struct {
	apod      string
	image     string
	video     string
	audio     string
	subtitles string
}

func (o output) createVideo() {
	shell := shell.Shell{Name: "ffmpeg"}

	var stderr bytes.Buffer
	shell.Stderr = &stderr

	args := []string{
		"-threads", "1",
		"-loop", "1",
		"-framerate", "1",
		"-i", o.image,
		"-i", o.audio,

		"-vf", "scale=1920:1080:force_original_aspect_ratio=decrease" +
			":flags=bicubic,pad=1920:1080:(ow-iw)/2:(oh-ih)/2,subtitles=" + o.subtitles,

		"-c:v", "libx264",
		"-preset", "ultrafast",
		"-tune", "stillimage",
		"-crf", "23",
		"-threads:v", "1",
		"-pix_fmt", "yuv420p",

		"-filter_threads", "1",
		"-filter_complex_threads", "1",

		"-c:a", "aac",
		"-b:a", "128k",
		"-ar", "44100",
		"-ac", "2",
		"-threads:a", "1",

		"-shortest",
		"-movflags", "+faststart",

		o.video,
	}

	if err := shell.Execute(args...); err != nil {
		log.Err.Fatalf("%v: stderr=%q", err, stderr.String())
	}
}

func (o output) upload(apod APOD) {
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
		video:     randFile(video),
		audio:     randFile(filepath.Join(tmpDir, "apod-audio-*.mp3")),
		subtitles: randFile(filepath.Join(tmpDir, "apod-subtitles-*.vtt")),
	}
}

func (o output) clean() {
	if cleanFiles {
		log.Info.Println("cleaning up...")
		for _, file := range []string{o.image, o.audio, o.subtitles} {
			if err := os.Remove(file); err != nil {
				log.Err.Fatalf("failed to remove file: %v", err)
			}
		}
	}
}
