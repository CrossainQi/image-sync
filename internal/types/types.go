package types

type PackageInfo struct {
    Name        string `json:"name"`
    Version     string `json:"version"`
    Filename    string `json:"filename"`
    URL         string `json:"url"`
    Checksum    string `json:"checksum"`
    ChecksumAlg string `json:"checksumAlg"`
}

type SyncReport struct {
    Added      []PackageInfo `json:"added"`
    Updated    []PackageInfo `json:"updated"`
    Failed     []string      `json:"failed"`
    DurationMs int64         `json:"durationMs"`
    Source     string        `json:"source"`
    Timestamp  int64         `json:"timestamp"`
}

type ManifestEntry struct {
    Version  string `json:"version"`
    Checksum string `json:"checksum"`
}

type SyncState struct {
    LastSyncTime int64                      `json:"lastSyncTime"`
    Manifest     map[string]ManifestEntry   `json:"manifest"`
}