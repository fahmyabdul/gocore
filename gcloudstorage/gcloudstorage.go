package gcloudstorage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
)

type GCloudStorage struct {
	bucketName string
	apiUrl     string
	timeout    time.Duration

	Client *storage.Client
	Bucket *storage.BucketHandle
}

func New(bucketName, apiUrl string, timeout int) (*GCloudStorage, error) {
	creds, err := google.FindDefaultCredentials(context.Background(), storage.ScopeReadWrite)
	if err != nil {
		return nil, err
	}

	client, err := storage.NewClient(context.Background(), option.WithCredentials(creds))
	if err != nil {
		return nil, err
	}

	return &GCloudStorage{
		bucketName: bucketName,
		apiUrl:     apiUrl,
		timeout:    time.Second * time.Duration(timeout),
		Client:     client,
		Bucket:     client.Bucket(bucketName),
	}, nil
}

func (g *GCloudStorage) setFolderObject(folderName string) string {
	return fmt.Sprintf("%s/", folderName)
}

func (g *GCloudStorage) Attrs() (*storage.BucketAttrs, error) {
	attrs, err := g.Bucket.Attrs(context.Background())
	if err != nil {
		return nil, err
	}

	return attrs, nil
}

func (g *GCloudStorage) Upload(file multipart.File, filename, contentType string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()

	writer := g.Bucket.Object(filename).NewWriter(ctx)
	writer.ContentType = contentType

	if _, err := io.Copy(writer, file); err != nil {
		return "", err
	}

	if err := writer.Close(); err != nil {
		return "", err
	}

	return writer.Attrs().MediaLink, nil
}

func (g *GCloudStorage) Delete(filename string) error {
	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()

	if err := g.Bucket.Object(filename).Delete(ctx); err != nil {
		return err
	}

	return nil
}

func (g *GCloudStorage) MoveFile(srcName, dstName string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()

	src := g.Bucket.Object(srcName)
	dst := g.Bucket.Object(dstName)
	// Check destination not exists
	dst = dst.If(storage.Conditions{DoesNotExist: true})

	attrs, err := dst.CopierFrom(src).Run(ctx)
	if err != nil {
		return "", err
	}
	if err := src.Delete(ctx); err != nil {
		return "", err
	}

	return attrs.MediaLink, nil
}

func (g *GCloudStorage) CreateFolder(folderName string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()

	writer := g.Bucket.Object(g.setFolderObject(folderName)).NewWriter(ctx)
	if _, err := io.Copy(writer, strings.NewReader(g.setFolderObject(folderName))); err != nil {
		return "", err
	}

	if err := writer.Close(); err != nil {
		return "", err
	}

	return writer.Attrs().MediaLink, nil
}

func (g *GCloudStorage) DeleteFolder(folderName string) error {
	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()

	if err := g.Bucket.Object(g.setFolderObject(folderName)).Delete(ctx); err != nil {
		return err
	}

	return nil
}
