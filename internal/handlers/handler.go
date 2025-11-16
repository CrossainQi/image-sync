package handlers

import "reposync/internal/types"

type ResolvedURL struct {
    URL string
}

type SourceHandler interface {
    DiscoverUpdates(state types.SyncState) ([]types.PackageInfo, error)
    ResolvePackage(pi types.PackageInfo) (ResolvedURL, error)
    Verify(pi types.PackageInfo, filePath string) error
}