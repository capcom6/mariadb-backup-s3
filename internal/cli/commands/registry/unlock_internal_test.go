package registry

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	registrydomain "github.com/capcom6/mariadb-backup-s3/internal/registry"
	"github.com/capcom6/mariadb-backup-s3/internal/storage"
)

func TestRemoveRegistryLock_DeletesLockObject(t *testing.T) {
	t.Parallel()
	backend := &storage.MockBackend{Mock: mock.Mock{}}
	backend.On("Delete", mock.Anything, registrydomain.LockObjectName()).Return(nil)

	err := removeRegistryLock(context.Background(), backend)
	require.NoError(t, err)
	backend.AssertExpectations(t)
}

func TestRemoveRegistryLock_MissingObjectIsNoOp(t *testing.T) {
	t.Parallel()
	backend := &storage.MockBackend{Mock: mock.Mock{}}
	backend.On("Delete", mock.Anything, registrydomain.LockObjectName()).Return(storage.ErrNotFound)

	err := removeRegistryLock(context.Background(), backend)
	require.NoError(t, err, "removing a missing lock must not fail")
	backend.AssertExpectations(t)
}

func TestRemoveRegistryLock_PropagatesOtherErrors(t *testing.T) {
	t.Parallel()
	backend := &storage.MockBackend{Mock: mock.Mock{}}
	backend.On("Delete", mock.Anything, registrydomain.LockObjectName()).Return(errors.New("network error"))

	err := removeRegistryLock(context.Background(), backend)
	require.ErrorContains(t, err, "network error")
	backend.AssertExpectations(t)
}

func TestLockObjectName(t *testing.T) {
	t.Parallel()
	assert.Equal(t, ".backup-registry.json.lock", registrydomain.LockObjectName())
}
