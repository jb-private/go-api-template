package cloud

import (
	"context"
	"io"
	"time"
)

type Object struct {
	Key, ContentType string
	Body             io.Reader
}
type ObjectInfo struct {
	Key, ETag string
	Size      int64
}
type ObjectStorage interface {
	Put(context.Context, Object) (ObjectInfo, error)
	SignedURL(context.Context, string, time.Duration) (string, error)
}
type SecretProvider interface {
	Get(context.Context, string) (string, error)
}
