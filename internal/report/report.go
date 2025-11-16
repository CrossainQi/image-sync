package report

import (
    "encoding/json"
    "os"
    "reposync/internal/types"
)

func Write(path string, r types.SyncReport) error {
    b, err := json.MarshalIndent(r, "", "  ")
    if err != nil { return err }
    return os.WriteFile(path, b, 0644)
}