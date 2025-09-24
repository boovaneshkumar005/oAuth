package drive

import (
	"context"
	"google-meeting-scheduler/auth"
	"google-meeting-scheduler/config"
	"io/ioutil"

	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type DriveService struct {
	svc *drive.Service
}

func NewDriveService() (*DriveService, error) {
	srv, err := drive.NewService(context.Background(), option.WithTokenSource(config.GoogleOAuthConfig.TokenSource(context.Background(), auth.Token)))
	if err != nil {
		return nil, err
	}
	return &DriveService{svc: srv}, nil
}

func (d *DriveService) ListFiles() ([]*drive.File, error) {
	res, err := d.svc.Files.List().PageSize(10).Fields("files(id, name)").Do()
	if err != nil {
		return nil, err
	}
	return res.Files, nil
}

func (d *DriveService) ReadFile(fileId string) ([]byte, error) {
	resp, err := d.svc.Files.Get(fileId).Download()
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return ioutil.ReadAll(resp.Body)
}
