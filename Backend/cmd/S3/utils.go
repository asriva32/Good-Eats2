package S3

import (
	"context"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

var (
	uploader  *manager.Uploader
	presigner *Presigner
)

func InitializeS3() {
	// IDK what this TODO() thing is
	presigner = &Presigner{}
	uploader = &manager.Uploader{}
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		log.Printf("error: %v", err)
		return
	}
	client := s3.NewFromConfig(cfg)
	uploader = manager.NewUploader(client)
	presigner.PresignClient = s3.NewPresignClient(client)
}

func HTTPPutFile(file multipart.File, url string) error {
	request, err := http.NewRequest(http.MethodPut, url, file)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "multipart/form-data")
	client := &http.Client{}
	_, err = client.Do(request)
	return err
}

func HTTPDeleteFile(url string) error {
	request, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{}
	_, err = client.Do(request)
	return err
}

func UploadFile(file multipart.File, fileHeader *multipart.FileHeader) (string, error) {
	fileName := fileHeader.Filename
	url, err := presigner.PutObject(context.TODO(), os.Getenv("AWS_BUCKET"), fileName, int64(time.Minute*15))
	if err != nil {
		return "", err
	}
	putErr := HTTPPutFile(file, url.URL)

	if putErr != nil {
		return "", putErr
	}
	return fileName, nil
}

func DeleteImage(fileName string) error {
	url, err := presigner.DeleteObject(context.TODO(), os.Getenv("AWS_BUCKET"), fileName)
	if err != nil {
		return err
	}
	putErr := HTTPDeleteFile(url.URL)

	if putErr != nil {
		return putErr
	}
	return nil
}
