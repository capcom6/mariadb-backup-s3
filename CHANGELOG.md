# Changelog

All notable changes to `mariadb-backup-s3` are documented in this file.

Entries follow the release history from newest to oldest. Dates are release (tag) dates.

## [Unreleased]

### New Features

#### Registry Lock Management

- **`registry unlock` command** — force-removes the registry lock file left behind by an interrupted run, so later registry operations are no longer blocked:
  ```bash
  mariadb-backup-s3 registry unlock --storage-url="s3://my-bucket/backups"
  ```
- Registry lock release now runs on a detached context with a 5-second timeout, so cancelling a run (Ctrl-C, context cancellation) no longer skips the unlock and leaves a stale lock behind.

## [0.13.0] - 2026-11-21

### New Features

#### Streaming Backups

- **Streamed logical backups** — new `--stream` flag pipes each `mariadb-dump` straight into the upload instead of writing dump files to the local disk, so no temp space is required. The backup is stored as a single `<timestamp>.sql.gz` artifact:
  ```bash
  mariadb-backup-s3 backup \
    --backup-method=mariadb-dump \
    --stream \
    --db-host=mariadb.example.com \
    --storage-url="s3://my-bucket/backups"
  ```
- **Streamed MongoDB backups** — `--stream` with `--db-engine=mongodb` sends a single `mongodump` archive stream straight into the upload, stored as `<timestamp>.mongo.gz`:
  ```bash
  mariadb-backup-s3 backup \
    --db-engine=mongodb \
    --mongo-uri=mongodb://mongo.example.com:27017 \
    --stream \
    --storage-url="s3://my-bucket/mongodb-backups"
  ```
- `restore` accepts the streamed artifacts: `*.sql.gz` extracts to the same per-database `.sql` files as a regular logical backup, and `*.mongo.gz` extracts to a single `<timestamp>.mongo` file (import with `mongorestore --archive=<file>`).

### Bug Fixes

- Fixed restore of streamed MongoDB backups: `*.mongo.gz` archives are recognized and extracted with the correct extension.

## [0.12.0] - 2026-11-04

### New Features

#### MongoDB Backup Support

- **`mongodump` engine** — `--db-engine=mongodb` takes a logical BSON backup of all databases via MongoDB Database Tools:
  ```bash
  mariadb-backup-s3 backup \
    --db-engine=mongodb \
    --db-host=mongo.example.com \
    --db-port=27017 \
    --db-user=backup \
    --storage-url="s3://my-bucket/mongodb-backups"
  ```
  Connection settings are passed to `mongodump` through a temporary config file outside the backup directory, so credentials never reach the command line or the archive. Use `--mongo-uri` instead of host/port/user to connect via a MongoDB connection URI.

### Bug Fixes

- Webhook notifications are disabled when no URL is configured, instead of attempting to notify an empty endpoint.

## [0.11.0] - 2026-08-05

### New Features

#### Logical Backups

- **`mariadb-dump` method** — `--backup-method=mariadb-dump` produces a logical SQL dump: one `.sql` file per database, tarred together, restored by importing the files you need:
  ```bash
  mariadb-backup-s3 backup \
    --backup-method=mariadb-dump \
    --db-host=mariadb.example.com \
    --storage-url="s3://my-bucket/backups"
  ```

## [0.10.0] - 2026-07-03

### New Features

#### Scheduler

- **Built-in scheduler daemon** — `mariadb-backup-s3 scheduler` runs backup and retention jobs on cron schedules from a YAML config, without external cron or systemd timers:
  ```bash
  mariadb-backup-s3 scheduler run --config scheduler.yaml      # start the daemon
  mariadb-backup-s3 scheduler check --config scheduler.yaml    # validate the config
  mariadb-backup-s3 scheduler status --config scheduler.yaml   # show job status
  ```
  Jobs run once and exit with `--once`, for testing.

#### Webhooks

- **CloudEvents-compatible webhooks** — the scheduler can notify a webhook URL after each job run with a CloudEvents-style JSON payload (event, job name, status, duration, error), configured with the top-level `webhook:` section of the scheduler config.

## [0.9.6] - 2026-06-27

### Bug Fixes

- The backup pipeline reports errors from every failed stage instead of stopping at the first, so a single run surfaces all problems at once.

## [0.9.5] - 2026-06-25

### Bug Fixes

- FTP storage detects "not found" responses more reliably, so a missing backup is reported as missing instead of as a generic transfer error.

## [0.9.4] - 2026-06-23

### Security

- Backup binaries are resolved with `PATH` lookup before execution, hardening the backup command against command injection through a crafted binary name.

## [0.9.3] - 2026-06-23

### Security

- The database password is passed to backup tools through the process environment instead of the command line, keeping it out of process listings.

## [0.9.2] - 2026-05-27

### Maintenance

- Updated dependencies.

## [0.9.1] - 2026-03-29

### New Features

#### Registry Locking

- **Registry lock** — registry reads and writes take a lock file in storage so concurrent runs cannot modify the registry at the same time.

## [0.9.0] - 2026-03-19

### New Features

#### Backup Registry

- **Backup registry** — every backup is tracked in a registry file in storage with id, filename, size, SHA256, status and tool metadata:
  ```bash
  mariadb-backup-s3 registry list --storage-url="s3://my-bucket/backups"

  # rebuild the registry from stored backups if it is missing
  mariadb-backup-s3 registry list --storage-url="s3://my-bucket/backups" --rebuild
  ```

#### Retention

- **`retention` command** — prunes old backups by count, age, or daily/weekly/monthly policies:
  ```bash
  mariadb-backup-s3 retention --storage-url="s3://my-bucket/backups" --retention-count=7
  mariadb-backup-s3 retention --storage-url="s3://my-bucket/backups" --max-age=168h
  mariadb-backup-s3 retention --storage-url="s3://my-bucket/backups" --keep-daily=7 --keep-weekly=4 --keep-monthly=12
  ```
  Use `--dry-run` to preview deletions without removing anything.
- Backups apply the retention policy automatically after each run; opt out with `--skip-retention`.

## [0.8.0] - 2026-02-12

### New Features

- **S3 multipart part size** — new `part-size` query parameter on `STORAGE__URL` controls the multipart upload part size in bytes (default `10485760`, minimum `5242880`, maximum `5368709120`):
  ```dotenv
  STORAGE__URL=s3://my-bucket/backups?part-size=20971520
  ```

## [0.7.1] - 2025-10-30

### Bug Fixes

- `LOG_LEVEL` and `LOG_FORMAT` values are matched case-insensitively, so `INFO` or `Json` work as well as `info` and `json`.

## [0.7.0] - 2025-10-30

### New Features

- **Custom backup binary path** — new `--db-backup-binary` flag (`DB__BACKUP_BINARY` / `MARIADB__BACKUP_BINARY`) points at a `mariadb-backup` binary in a non-standard location.

## [0.6.0] - 2025-10-28

### New Features

- **Structured logging** — log level, format and destination are configurable:
  ```bash
  export LOG_LEVEL=debug      # debug | info | warn | error | fatal
  export LOG_FORMAT=json      # human (default) | json
  export LOG_OUTPUT=/var/log/mariadb-backup-s3.log   # stdout (default) | stderr | file path
  export NO_COLOR=1           # disable colored output
  ```

### Bug Fixes

- Storage URL and restore configuration are validated up front, with clear errors for invalid input.

## [0.5.2] - 2025-10-26

### New Features

- **Version information** — `--version` prints version, build date, git commit and Go version.

## [0.5.1] - 2025-10-23

### Maintenance

- Release builds migrated to GoReleaser Docker v2; CI housekeeping.

## [0.5.0] - 2025-10-11

### New Features

#### Restore

- **`restore` command** — downloads, decrypts and extracts a backup into a target directory, selecting the backup by filename, `--latest`, or `--backup-id`:
  ```bash
  mariadb-backup-s3 restore \
    --storage-url="s3://my-bucket/backups" \
    --target-dir=/tmp/restore \
    --latest
  ```

#### Encryption

- **Client-side encryption** — optional AES-256-GCM encryption of backups before upload, with HKDF-SHA256 key derivation and a fresh nonce per backup. Enable with a base64 key:
  ```bash
  openssl rand -base64 32   # generate a key
  export ENCRYPTION__KEY=<key>
  ```
  Encrypted backups use the `.enc` suffix and are decrypted automatically by `restore`.

## [0.4.0] - 2025-10-02

### Security

- Backup tool options (`--db-backup-options`) are sanitized and backup tools are executed without a shell, preventing shell injection through option strings.

## [0.3.0] - 2025-08-28

### New Features

- **FTP storage** — `STORAGE__URL` accepts `ftp://username:password@host:port/path`. The username defaults to `anonymous`.

## [0.2.1] - 2025-08-21

### Maintenance

- Migrated to AWS SDK for Go v2.

## [0.2.0] - 2025-08-04

### New Features

- **Filesystem storage** — `STORAGE__URL` accepts `file:///absolute/path` for local or volume-backed backups.

## [0.1.1] - 2025-03-21

### Maintenance

- Docker images are built and published from CI.

## [0.1.0] - 2024-10-01

### New Features

- **Over-limit cleanup** — backups beyond the configured maximum count are deleted automatically after upload, falling back to one-by-one deletion when the storage backend does not support bulk delete.

## [0.0.2] - 2024-07-29

### Bug Fixes

- The tool shuts down cleanly on SIGINT/SIGTERM.

## [0.0.1] - 2024-07-26

### New Features

- Initial release: physical MariaDB backups compressed and uploaded to S3-compatible storage.
