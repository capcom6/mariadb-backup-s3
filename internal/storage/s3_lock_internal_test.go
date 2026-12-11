package storage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newS3TestStorage(t *testing.T, handler http.Handler) *s3Storage {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("key", "secret", "")),
		config.WithRetryMaxAttempts(1),
	)
	require.NoError(t, err)

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(server.URL)
		o.UsePathStyle = true
	})

	return &s3Storage{bucket: "test-bucket", prefix: "host/", client: client}
}

func TestS3Lock_PutsConditionalObject(t *testing.T) {
	t.Parallel()

	putHeaders := make(chan string, 1)
	s := newS3TestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		putHeaders <- r.Header.Get("If-None-Match")
		w.Header().Set("ETag", `"etag"`)
		w.WriteHeader(http.StatusOK)
	}))

	locker, err := s.Lock(context.Background(), ".backup-registry.json")
	require.NoError(t, err)
	assert.Equal(t, "*", <-putHeaders)
	require.IsType(t, &s3Locker{}, locker)
	assert.Equal(t, "host/.backup-registry.json.lock", locker.(*s3Locker).key)
}

func TestS3Lock_FailsWhenLockExists(t *testing.T) {
	t.Parallel()

	s := newS3TestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusPreconditionFailed)
	}))

	_, err := s.Lock(context.Background(), ".backup-registry.json")
	assert.ErrorIs(t, err, ErrLockFailed)
}

func TestS3Unlock_DeletesLockObject(t *testing.T) {
	t.Parallel()

	var deletes atomic.Int32
	s := newS3TestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletes.Add(1)
			assert.Equal(t, "/test-bucket/host/.backup-registry.json.lock", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	locker, err := s.Lock(context.Background(), ".backup-registry.json")
	require.NoError(t, err)
	require.NoError(t, locker.Unlock(context.Background()))
	assert.Equal(t, int32(1), deletes.Load())
}

func TestS3Unlock_DoesNotRetryFailedDelete(t *testing.T) {
	t.Parallel()

	var deletes atomic.Int32
	s := newS3TestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusOK)
			return
		}
		deletes.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))

	locker, err := s.Lock(context.Background(), ".backup-registry.json")
	require.NoError(t, err)
	require.Error(t, locker.Unlock(context.Background()))
	assert.Equal(t, int32(1), deletes.Load())
}

func TestS3Unlock_DoesNotSendDeleteWithCanceledContext(t *testing.T) {
	t.Parallel()

	var deletes atomic.Int32
	s := newS3TestStorage(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletes.Add(1)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	locker, err := s.Lock(context.Background(), ".backup-registry.json")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = locker.Unlock(ctx)
	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, int32(0), deletes.Load())
}
