package downloader

import (
    "errors"
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "sync"
    "time"
    "reposync/internal/types"
    "reposync/internal/util"
)

type Result struct {
    Package types.PackageInfo
    Path    string
    Err     error
}

type Config struct {
    Concurrency int
    Retries     int
    ChecksumAlg string
    CacheDir    string
    Mirrors     []string
}

func ensureDir(p string) error {
    return os.MkdirAll(filepath.Dir(p), 0755)
}

func urlWithMirror(mirror string, pi types.PackageInfo) string {
    if mirror == "" { return pi.URL }
    return fmt.Sprintf("%s%s", mirror, pi.Filename)
}

func DownloadAll(pkgs []types.PackageInfo, cfg Config) []Result {
    out := make([]Result, len(pkgs))
    ch := make(chan int)
    var wg sync.WaitGroup
    sem := make(chan struct{}, cfg.Concurrency)
    for i := range pkgs {
        wg.Add(1)
        go func(idx int) {
            defer wg.Done()
            sem <- struct{}{}
            res := downloadOne(pkgs[idx], cfg)
            <-sem
            out[idx] = res
            ch <- idx
        }(i)
    }
    go func() { wg.Wait(); close(ch) }()
    for range ch {}
    return out
}

func downloadOne(pi types.PackageInfo, cfg Config) Result {
    p := filepath.Join(cfg.CacheDir, pi.Name, pi.Version, filepath.Base(pi.Filename))
    if err := ensureDir(p); err != nil { return Result{Package: pi, Path: "", Err: err} }
    if _, err := os.Stat(p); err == nil {
        ok, verr := util.VerifyFile(p, pi.ChecksumAlg, pi.Checksum)
        if verr == nil && ok { return Result{Package: pi, Path: p, Err: nil} }
    }
    mirrors := append([]string{""}, cfg.Mirrors...)
    var lastErr error
    for _, m := range mirrors {
        u := urlWithMirror(m, pi)
        if err := fetch(u, p, cfg.Retries); err != nil { lastErr = err; continue }
        ok, verr := util.VerifyFile(p, pi.ChecksumAlg, pi.Checksum)
        if verr != nil || !ok { lastErr = errors.New("checksum mismatch"); continue }
        return Result{Package: pi, Path: p, Err: nil}
    }
    return Result{Package: pi, Path: "", Err: lastErr}
}

func fetch(url string, dest string, retries int) error {
    var err error
    for i := 0; i <= retries; i++ {
        err = download(url, dest)
        if err == nil { return nil }
        d := time.Duration(1<<uint(i)) * time.Second
        time.Sleep(d)
    }
    return err
}

func download(u string, dest string) error {
    resp, err := http.Get(u)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode != 200 { return fmt.Errorf("http %d", resp.StatusCode) }
    tmp := dest + ".part"
    f, err := os.Create(tmp)
    if err != nil { return err }
    if _, err := io.Copy(f, resp.Body); err != nil { f.Close(); os.Remove(tmp); return err }
    f.Close()
    return os.Rename(tmp, dest)
}