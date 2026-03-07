package backend

import (
	"context"
	"time"
)

// Manifest represents the remote sync manifest for a profile.
type Manifest struct {
	DeviceID          string            `json:"device_id"`
	LastSyncTimestamp time.Time         `json:"last_sync_timestamp"`
	FileChecksums     map[string]string `json:"file_checksums"`
	Iterations        int               `json:"iterations,omitempty"` // PBKDF2 iterations used
}

// Backend defines the interface for remote storage providers.
type Backend interface {
	GetManifest(ctx context.Context, profileName string) (*Manifest, error)
	PutManifest(ctx context.Context, profileName string, manifest *Manifest) error
	UploadFile(ctx context.Context, profileName, relPath, localPath string, iterations int) error
	DownloadFile(ctx context.Context, profileName, relPath, localPath string, iterations int) error
	DeleteFile(ctx context.Context, profileName, relPath string) error
	ListRemoteProfiles(ctx context.Context) ([]string, error)
}
