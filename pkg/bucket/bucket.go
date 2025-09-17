package bucket

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
	"github.com/slenderb13/bday/pkg/media"
	"github.com/slenderb13/bday/pkg/room"
)


func CreateS3Client() (*s3.Client, error) {
	err := godotenv.Load()

	if err != nil {
		return nil, err
	}

	var accessKeyId = os.Getenv("R2_ACCESS_KEY_ID")
	var accessKeySecret = os.Getenv("R2_SECRET_ACCESS_KEY")
	var r2BucketUrl = os.Getenv("R2_URL")

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyId, accessKeySecret, "")),
		config.WithRegion("auto"),
	)

	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(r2BucketUrl)
	})

	return client, nil
}

// Generates a presigned url for the s3 bucket file.
// The url can be used to download the file.
func GeneratePresignedUrl(room *room.Room,  media *media.Media) (string, error) {
	client, err := CreateS3Client()

	if err != nil {
		return "", err
	}

	presigner := s3.NewPresignClient(client)

	filename := fmt.Sprintf("%s:%s:%s", room.ID.String(), media.ID.String(), media.Name)
	presignedUrl, err := presigner.PresignGetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String("bday"),
		Key:    aws.String(filename),
	}, func(po *s3.PresignOptions) {
		po.Expires = time.Minute
	})

	if err != nil {
		return "", err
	}

	return presignedUrl.URL, nil

}

func UploadMediaToBucket(room *room.Room, media *media.Media, mediaBytes []byte) error {
	fmt.Println("Preparing to send to bucket")
	client, err := CreateS3Client()

	if err != nil {
		return err
	}

	filename := fmt.Sprintf("%s:%s:%s", room.ID.String(), media.ID.String(), media.Name)
	_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String("bday"),
		Key:    aws.String(filename),
		Body:   bytes.NewReader(mediaBytes),
	})

	if err != nil {
		return fmt.Errorf("Could not upload file to bucket: %s", err)
	}

	fmt.Println("Sent correctly")
	return nil
}
