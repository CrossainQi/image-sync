package main

import (
    "flag"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"
    "reposync/internal/config"
    "reposync/internal/logging"
    "reposync/internal/state"
    "reposync/internal/report"
    "reposync/internal/downloader"
    "reposync/internal/handlers"
    pip "reposync/internal/handlers/pip"
    maven "reposync/internal/handlers/maven"
    "reposync/internal/packager"
    "reposync/internal/importexport"
    "reposync/internal/types"
    "reposync/internal/nexus"
)

func main() {
    if len(os.Args) < 2 { fmt.Println("usage: reposync <sync|download|export|import|upload>" ); os.Exit(1) }
    cmd := os.Args[1]
    switch cmd {
    case "sync":
        syncCmd(os.Args[2:])
    case "download":
        downloadCmd(os.Args[2:])
    case "export":
        exportCmd(os.Args[2:])
    case "import":
        importCmd(os.Args[2:])
    case "upload":
        uploadCmd(os.Args[2:])
    default:
        fmt.Println("unknown command")
        os.Exit(1)
    }
}

func loadConfig(fs *flag.FlagSet) (config.Config, *logging.Logger) {
    cfgPath := fs.String("config", "", "")
    mode := fs.String("mode", "", "")
    concurrency := fs.Int("concurrency", 0, "")
    logLevel := fs.String("log-level", "", "")
    checksum := fs.String("checksum", "", "")
    cacheDir := fs.String("cache-dir", "", "")
    fs.Parse(os.Args[len(os.Args)-fs.NFlag():])
    c, _ := config.Load(*cfgPath)
    cli := map[string]string{}
    if *mode != "" { cli["sync.mode"] = *mode }
    if *concurrency != 0 { cli["sync.concurrency"] = fmt.Sprintf("%d", *concurrency) }
    if *logLevel != "" { cli["log.level"] = *logLevel }
    if *checksum != "" { cli["sync.checksum"] = *checksum }
    if *cacheDir != "" { cli["sync.cache_dir"] = *cacheDir }
    c = config.ApplyCLI(c, cli)
    c, _ = config.ApplyEnv(c)
    config.Validate(c)
    lg, err := logging.New(c.Log.Level, c.Log.File)
    if err != nil { fmt.Println(err); os.Exit(1) }
    return c, lg
}

func handlerFor(c config.Config) handlers.SourceHandler {
    switch c.Source.Type {
    case "pip":
        return pip.New(c)
    case "maven":
        return maven.New(c)
    default:
        return nil
    }
}

func syncCmd(args []string) {
    fs := flag.NewFlagSet("sync", flag.ExitOnError)
    c, lg := loadConfig(fs)
    h := handlerFor(c)
    if h == nil { lg.Error("unsupported source.type"); os.Exit(1) }
    st, _ := state.Load(c.Sync.CacheDir, c.Source.Type)
    t0 := time.Now()
    updates, err := h.DiscoverUpdates(st)
    if err != nil { lg.Error("discover failed"); os.Exit(1) }
    cfg := downloader.Config{Concurrency: c.Sync.Concurrency, Retries: c.Sync.Retries, ChecksumAlg: c.Sync.Checksum, CacheDir: c.Sync.CacheDir, Mirrors: c.Source.Mirrors}
    results := downloader.DownloadAll(updates, cfg)
    var added []types.PackageInfo
    var updated []types.PackageInfo
    var failed []string
    for _, r := range results {
        if r.Err != nil { failed = append(failed, r.Package.Name+"@"+r.Package.Version); continue }
        key := r.Package.Name
        me := st.Manifest[key]
        if me.Version == "" { added = append(added, r.Package) } else { updated = append(updated, r.Package) }
        st.Manifest[key] = types.ManifestEntry{Version: r.Package.Version, Checksum: r.Package.Checksum}
    }
    state.Save(c.Sync.CacheDir, c.Source.Type, st)
    rep := types.SyncReport{Added: added, Updated: updated, Failed: failed, DurationMs: time.Since(t0).Milliseconds(), Source: c.Source.Type, Timestamp: time.Now().Unix()}
    if c.Report.Path != "" { report.Write(c.Report.Path, rep) }
    lg.Info("sync done")
}

func downloadCmd(args []string) {
    fs := flag.NewFlagSet("download", flag.ExitOnError)
    name := fs.String("name", "", "")
    version := fs.String("version", "", "")
    c, lg := loadConfig(fs)
    h := handlerFor(c)
    if h == nil { lg.Error("unsupported source.type"); os.Exit(1) }
    pi := types.PackageInfo{Name: *name, Version: *version}
    u, err := h.ResolvePackage(pi)
    if err != nil { lg.Error("resolve failed"); os.Exit(1) }
    pi.URL = u.URL
    cfg := downloader.Config{Concurrency: 1, Retries: c.Sync.Retries, ChecksumAlg: c.Sync.Checksum, CacheDir: c.Sync.CacheDir, Mirrors: c.Source.Mirrors}
    res := downloader.DownloadAll([]types.PackageInfo{pi}, cfg)
    if len(res) == 0 || res[0].Err != nil { lg.Error("download failed"); os.Exit(1) }
    lg.Info("download ok")
}

func exportCmd(args []string) {
    fs := flag.NewFlagSet("export", flag.ExitOnError)
    bundle := fs.String("bundle", "", "")
    c, lg := loadConfig(fs)
    if c.Sync.BundleFormat == "zip" { 
        if err := packager.Zip(c.Sync.CacheDir, *bundle); err != nil { lg.Error("export failed"); os.Exit(1) }
    } else {
        if err := packager.TarGz(c.Sync.CacheDir, *bundle); err != nil { lg.Error("export failed"); os.Exit(1) }
    }
    lg.Info("export ok")
}

func importCmd(args []string) {
    fs := flag.NewFlagSet("import", flag.ExitOnError)
    bundle := fs.String("bundle", "", "")
    dest := fs.String("dest", "", "")
    fs.Parse(args)
    if strings.HasSuffix(*bundle, ".zip") { 
        if err := importexport.ImportZip(*bundle, *dest); err != nil { fmt.Println(err); os.Exit(1) }
    } else { 
        if err := importexport.ImportTarGz(*bundle, *dest); err != nil { fmt.Println(err); os.Exit(1) }
    }
    fmt.Println("import ok")
}

func uploadCmd(args []string) {
    fs := flag.NewFlagSet("upload", flag.ExitOnError)
    bundle := fs.String("bundle", "", "")
    fs.Parse(args)
    c, lg := loadConfig(flag.NewFlagSet("cfg", flag.ExitOnError))
    if c.Nexus.URL == "" || c.Nexus.Repo == "" { lg.Error("nexus missing"); os.Exit(1) }
    remote := "uploads/" + filepath.Base(*bundle)
    err := nexusUploadRaw(c, *bundle, remote)
    if err != nil { lg.Error("upload failed"); os.Exit(1) }
    lg.Info("upload ok")
}

func nexusUploadRaw(c config.Config, bundle string, remote string) error {
    cfg := nexus.Config{URL: c.Nexus.URL, Repo: c.Nexus.Repo, Username: c.Nexus.Auth.Username, Password: c.Nexus.Auth.Password}
    return nexus.UploadRaw(cfg, bundle, remote)
}