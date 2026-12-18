package uploader

import (
	"context"
	"fmt"

	"golang.org/x/oauth2"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
)

func UploadGoogleDrive(file File, credsFile string) (string, error) {
	ctx := context.Background()

	// already called in start of the ./upload.go so tokens.json should be present by now ig?
	token, err := GoogleDriveGetTokenSource(credsFile)
	if err != nil {
		return "", fmt.Errorf("'GoogleDriveGetTokenSource': %v", err)
	}

	client := oauth2.NewClient(ctx, token)

	service, err := drive.NewService(
		ctx,
		option.WithHTTPClient(client),
	)
	if err != nil {
		return "", err
	}

	metadata := &drive.File{
		Name:     file.Name,
		MimeType: file.MimeType,
	}

	uploaded, err := service.Files.Create(metadata).
		Media(file.Reader, googleapi.ChunkSize(10*1024*1024)).
		Fields("id,name,mimeType,size,webViewLink,webContentLink").
		Do()

	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}

	// Make uploaded video publicly accessible.
	permission := &drive.Permission{
		Type: "anyone",
		Role: "reader",
	}

	_, err = service.Permissions.Create(
		uploaded.Id,
		permission,
	).Do()

	if err != nil {
		return "", fmt.Errorf(
			"uploaded but public permission failed: %w",
			err,
		)
	}

	return fmt.Sprintf(
		"https://drive.google.com/uc?export=download&id=%s", uploaded.Id,
	), nil
}

func GoogleDriveGetTokenSource(credsFile string) (oauth2.TokenSource, error) {
	return GoogleTokenSourceFromCredentials(credsFile, "drive_token.json", drive.DriveScope)
}
