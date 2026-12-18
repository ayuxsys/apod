package main

import (
	"context"
	"os"

	"github.com/ayuxsys/apod/uploader"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"google.golang.org/api/youtube/v3"
)

func init() {
	// load token.json in advance type shit
	if ytCredsJSONFile != "" {
		if _, err := uploader.YTGetTokenSource(context.Background(), ytCredsJSONFile); err != nil {
			log.Err.Fatal("'uploader.YTGetTokenSource': ", err)
		}
	}
}

func (o output) upload(apod APOD) {
	o.upYT(apod)
	o.upPG(apod)
}

func (o output) upPG(apod APOD) {
	if postgresURL != "" {
		video := uploader.PGVideo{
			Name:        apod.Title + ".mp4",
			ContentType: "video/mp4",
			FileData:    must.Eval(os.ReadFile(o.video)),
		}
		if err := video.Upload(postgresURL); err != nil {
			log.Err.Printf("error while uploading video to posgtess: %v", err)
		}
	}
}

func (o output) upYT(apod APOD) {
	if ytCredsJSONFile != "" {
		yt := uploader.Youtube{CredsJSON: ytCredsJSONFile}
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
