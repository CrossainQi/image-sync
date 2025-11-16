package state

import (
    "encoding/json"
    "os"
    "path/filepath"
    "reposync/internal/types"
    "time"
)

func statePath(cacheDir string, t string) string {
    return filepath.Join(cacheDir, "state", t, "manifest.json")
}

func Load(cacheDir string, t string) (types.SyncState, error) {
    var s types.SyncState
    p := statePath(cacheDir, t)
    b, err := os.ReadFile(p)
    if err != nil {
        s.Manifest = map[string]types.ManifestEntry{}
        return s, nil
    }
    if err := json.Unmarshal(b, &s); err != nil {
        s.Manifest = map[string]types.ManifestEntry{}
        return s, nil
    }
    if s.Manifest == nil { s.Manifest = map[string]types.ManifestEntry{} }
    return s, nil
}

func Save(cacheDir string, t string, s types.SyncState) error {
    s.LastSyncTime = time.Now().Unix()
    p := statePath(cacheDir, t)
    if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil { return err }
    b, err := json.MarshalIndent(s, "", "  ")
    if err != nil { return err }
    return os.WriteFile(p, b, 0644)
}