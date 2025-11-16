package nexus

import (
    "bytes"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "strings"
)

type Config struct {
    URL      string
    Repo     string
    Username string
    Password string
}

func UploadRaw(cfg Config, bundlePath string, remotePath string) error {
    b, err := os.ReadFile(bundlePath)
    if err != nil { return err }
    u := strings.TrimRight(cfg.URL, "/") + "/repository/" + cfg.Repo + "/" + strings.TrimLeft(remotePath, "/")
    req, err := http.NewRequest("PUT", u, bytes.NewReader(b))
    if err != nil { return err }
    req.SetBasicAuth(cfg.Username, cfg.Password)
    req.Header.Set("Content-Type", "application/octet-stream")
    resp, err := http.DefaultClient.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 { return fmt.Errorf("http %d", resp.StatusCode) }
    return nil
}

func UploadMaven(cfg Config, group string, artifact string, version string, filePath string) error {
    u := strings.TrimRight(cfg.URL, "/") + "/repository/" + cfg.Repo + "/" + strings.ReplaceAll(group, ".", "/") + "/" + artifact + "/" + version + "/" + filepath.Base(filePath)
    f, err := os.Open(filePath)
    if err != nil { return err }
    defer f.Close()
    req, err := http.NewRequest("PUT", u, f)
    if err != nil { return err }
    req.SetBasicAuth(cfg.Username, cfg.Password)
    req.Header.Set("Content-Type", "application/octet-stream")
    resp, err := http.DefaultClient.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("http %d %s", resp.StatusCode, string(body))
    }
    return nil
}