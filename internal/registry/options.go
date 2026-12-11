package registry

import "github.com/capcom6/mariadb-backup-s3/internal/logging"

type options struct {
	withRecovery bool
	logger       logging.Logger
}

type Option func(*options)

func WithRecovery() Option {
	return func(o *options) {
		o.withRecovery = true
	}
}

func WithLogger(logger logging.Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}
