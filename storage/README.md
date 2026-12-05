# Storage

This directory contains components responsible for managing file storage operations within the application.

It provides a centralized abstraction for storing, retrieving, deleting, and managing files across different storage backends, such as local filesystem, Amazon S3, Google Cloud Storage, or other object storage services.

## Purpose

- Centralize file storage operations.
- Provide a consistent interface for different storage backends.
- Separate file management logic from application business logic.
- Support local and cloud-based storage solutions.
- Simplify switching between storage providers.
- Ensure reusable and maintainable storage components.

## Directory Structure

```text
storage/
├── local/
│   └── storage.go
├── s3/
│   └── storage.go
├── interfaces.go
└── README.md
```

## Responsibilities

Each storage implementation should handle:

- **Upload:** Store files in the configured storage backend.
- **Download:** Retrieve files from storage.
- **Delete:** Remove files from storage.
- **Exists:** Check whether a file exists.
- **Get URL:** Generate or retrieve file access URLs when supported.
- **File Management:** Handle file paths, names, and metadata.
- **Error Handling:** Handle storage errors, missing files, and permission issues.

## Storage Interface Example

```go
package storage

import (
    "context"
    "io"
)

type Storage interface {
    Upload(ctx context.Context, path string, file io.Reader) error
    Download(ctx context.Context, path string) (io.ReadCloser, error)
    Delete(ctx context.Context, path string) error
    Exists(ctx context.Context, path string) (bool, error)
}
```

## Guidelines

1. Create a separate package for each storage backend.
2. Use a common interface to standardize storage operations.
3. Keep storage implementation details isolated from business logic.
4. Use context for operations that may involve network or filesystem I/O.
5. Avoid hardcoding storage credentials and configuration.
6. Validate file paths and file names to prevent path traversal vulnerabilities.
7. Handle errors explicitly and return meaningful errors.
8. Reuse storage instances instead of initializing them for every operation.

## Scope

This directory is intended exclusively for file storage operations.

It should not contain:

- Application business logic.
- Database queries or repository implementations.
- HTTP handlers for incoming requests.
- External REST API client implementations.
- Business-specific file processing workflows.