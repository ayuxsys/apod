package main

import (
	"context"

	"github.com/ayuxsys/apod/uploader"
	"github.com/ayuxsys/pkg/log"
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
