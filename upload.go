package main

import (
	"os"
	"path/filepath"

	"github.com/ayuxsys/apod/uploader"
	"github.com/ayuxsys/pkg/log"
	"github.com/ayuxsys/pkg/must"
	"google.golang.org/api/youtube/v3"
)

func preloadOAuthTokens() {
	// load token.json in advance type shit
	if uploadYouTube {
		if _, err := uploader.YTGetTokenSource(googleOAuthCreds); err != nil {
			log.Err.Println("'uploader.YTGetTokenSource': ", err)
		}
	}

	if uploadDrive {
		if _, err := uploader.GoogleDriveGetTokenSource(googleOAuthCreds); err != nil {
			log.Err.Println("'uploader.GoogleDriveGetTokenSource': ", err)
		}
	}

	log.OK.Println("loaded oauth tokens")
}

func (o output) upload(apod APOD) {
	var videoCloudURL string

	o.upYT(apod)
	o.upPG(apod)

	f := must.Eval(os.Open(o.video))
	defer f.Close()

	file := uploader.File{
		Name:     filepath.Base(o.video),
		Reader:   f,
		MimeType: "video/mp4",
	}

	videoCloudURL = o.upDrive(file)

	if uploadInsta {
		if videoCloudURL == "" {
			log.Err.Println("upload instagram required atleast one url of video uploaded to a cloud")
		} else {
			insta := uploader.Instagram{
				AccountID: instaAccID,
				ApiKey:    instaAPIKey,
			}
			if err := insta.Upload(videoCloudURL, apod.InstaCaption()); err != nil {
				log.Err.Println("insta upload", err)
			}
		}
	}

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
	f := must.Eval(os.Open(o.video))
	defer f.Close()
	if uploadYouTube {
		yt := uploader.Youtube{CredsJSON: googleOAuthCreds}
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

func (o output) upDrive(file uploader.File) string {
	var url string

	if uploadDrive {
		var err error
		url, err = uploader.UploadGoogleDrive(file, googleOAuthCreds)
		if err != nil {
			log.Err.Printf("upload to google drive failed: %v", err)
		} else {
			log.Info.Println("uploaded to google drive", url)
		}
	}

	return url
}
