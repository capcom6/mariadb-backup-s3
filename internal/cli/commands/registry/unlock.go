package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/capcom6/mariadb-backup-s3/internal/cli/flags"
	"github.com/capcom6/mariadb-backup-s3/internal/config"
	"github.com/capcom6/mariadb-backup-s3/internal/core/codes"
	"github.com/capcom6/mariadb-backup-s3/internal/logging"
	"github.com/capcom6/mariadb-backup-s3/internal/registry"
	"github.com/capcom6/mariadb-backup-s3/internal/storage"
	"github.com/urfave/cli/v3"
)

func UnlockCommand() *cli.Command {
	fl := flags.Storage()

	return &cli.Command{
		Name:    "unlock",
		Aliases: []string{"u"},
		Usage:   "Force-remove the registry lock file from storage",
		Flags:   fl,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			logger := logging.GetLogger(ctx)
			if logger == nil {
				return cli.Exit("failed to retrieve logger", codes.InternalError)
			}

			u, err := (config.Storage{URL: cmd.String("storage-url")}).GetURL()
			if err != nil {
				logger.Error(ctx, "Failed to parse storage URL", err)
				return cli.Exit("invalid storage url", codes.ParamsError)
			}

			storageSvc, err := storage.New(u)
			if err != nil {
				logger.Error(ctx, "Failed to initialize storage backend", err)
				return cli.Exit("failed to initialize storage backend", codes.InternalError)
			}
			defer func() {
				if closeErr := storageSvc.Close(); closeErr != nil {
					logger.Error(ctx, "Failed to close storage backend", closeErr)
				}
			}()

			if removeErr := removeRegistryLock(ctx, storageSvc); removeErr != nil {
				logger.Error(ctx, "Failed to remove registry lock", removeErr)
				return cli.Exit("failed to remove registry lock", codes.InternalError)
			}

			logger.Info(ctx, "Registry lock cleared", logging.Fields{
				"object": registry.LockObjectName(),
			})

			return nil
		},
	}
}

func removeRegistryLock(ctx context.Context, s storage.Backend) error {
	if err := s.Delete(ctx, registry.LockObjectName()); err != nil && !errors.Is(err, storage.ErrNotFound) {
		return fmt.Errorf("failed to delete lock: %w", err)
	}

	return nil
}
