package infrastructure

import (
	"bytes"
	"context"
	"log/slog"
	"net/url"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Storage — S3/MinIO: загрузка и удаление объектов (path-style, локальный endpoint).
type S3Storage struct {
	client *minio.Client
	bucket string
}

func NewS3Storage(cfg Config) (*S3Storage, error) {
	u, err := url.Parse(cfg.S3Endpoint)
	if err != nil {
		return nil, err
	}
	client, err := minio.New(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: u.Scheme == "https",
	})
	if err != nil {
		return nil, err
	}
	return &S3Storage{client: client, bucket: cfg.S3Bucket}, nil
}

// Put — объект с контент-типом (картинки товара и превью).
func (s *S3Storage) Put(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, key, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		slog.Error("s3 put failed", "key", key, "err", err)
	}
	return err
}

// Remove — удаление объекта (ошибка удаления не валит ответ — паритет: объект мог не дожить).
func (s *S3Storage) Remove(ctx context.Context, key string) error {
	return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
}
