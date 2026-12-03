package minio

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	mio "github.com/minio/minio-go/v7"
)

// EnsurePublicReadBucket creates the bucket when missing and allows anonymous GetObject.
func EnsurePublicReadBucket(ctx context.Context, client Client) error {
	return EnsurePublicReadPrefixesBucket(ctx, client, []string{""})
}

// EnsurePublicReadPrefixesBucket creates the bucket when missing and restricts anonymous GetObject to prefixes.
func EnsurePublicReadPrefixesBucket(ctx context.Context, client Client, prefixes []string) error {
	c, ok := client.(minioClient)
	if !ok {
		return nil
	}

	exists, err := c.client.BucketExists(ctx, c.bucket)
	if err != nil {
		return fmt.Errorf("minio bucket exists: %w", err)
	}
	if !exists {
		if err := c.client.MakeBucket(ctx, c.bucket, mio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("minio make bucket: %w", err)
		}
	}

	resources := make([]string, 0, len(prefixes))
	for _, p := range prefixes {
		clean := strings.TrimPrefix(strings.TrimSpace(p), "/")
		resources = append(resources, fmt.Sprintf("arn:aws:s3:::%s/%s*", c.bucket, clean))
	}
	if len(resources) == 0 {
		return nil
	}

	doc := map[string]any{
		"Version": "2012-10-17",
		"Statement": []map[string]any{{
			"Effect":    "Allow",
			"Principal": map[string]any{"AWS": []string{"*"}},
			"Action":    []string{"s3:GetObject"},
			"Resource":  resources,
		}},
	}
	policyBytes, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("minio bucket policy marshal: %w", err)
	}
	if err := c.client.SetBucketPolicy(ctx, c.bucket, string(policyBytes)); err != nil {
		return fmt.Errorf("minio bucket policy: %w", err)
	}

	return nil
}
