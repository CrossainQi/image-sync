package config

import (
    "errors"
    "os"
    "strings"
    "gopkg.in/yaml.v3"
)

type SourceConfig struct {
    Type    string   `yaml:"type"`
    Primary string   `yaml:"primary"`
    Mirrors []string `yaml:"mirrors"`
    Packages []string `yaml:"packages"`
}

type SyncConfig struct {
    Mode        string `yaml:"mode"`
    Concurrency int    `yaml:"concurrency"`
    Retries     int    `yaml:"retries"`
    Checksum    string `yaml:"checksum"`
    CacheDir    string `yaml:"cache_dir"`
    BundleFormat string `yaml:"bundle_format"`
}

type TargetConfig struct {
    Path string `yaml:"path"`
}

type NexusAuth struct {
    Username string `yaml:"username"`
    Password string `yaml:"password"`
}

type NexusConfig struct {
    URL  string    `yaml:"url"`
    Repo string    `yaml:"repo"`
    Auth NexusAuth `yaml:"auth"`
}

type LogConfig struct {
    Level string `yaml:"level"`
    File  string `yaml:"file"`
}

type ReportConfig struct {
    Path string `yaml:"path"`
}

type Config struct {
    Source SourceConfig `yaml:"source"`
    Sync   SyncConfig   `yaml:"sync"`
    Target TargetConfig `yaml:"target"`
    Nexus  NexusConfig  `yaml:"nexus"`
    Log    LogConfig    `yaml:"log"`
    Report ReportConfig `yaml:"report"`
}

func Load(path string) (Config, error) {
    var c Config
    if path != "" {
        b, err := os.ReadFile(path)
        if err != nil {
            return c, err
        }
        if err := yaml.Unmarshal(b, &c); err != nil {
            return c, err
        }
    }
    return c, nil
}

func ApplyCLI(c Config, kv map[string]string) Config {
    if v := kv["source.type"]; v != "" { c.Source.Type = v }
    if v := kv["source.primary"]; v != "" { c.Source.Primary = v }
    if v := kv["sync.mode"]; v != "" { c.Sync.Mode = v }
    if v := kv["sync.concurrency"]; v != "" { c.Sync.Concurrency = atoi(v) }
    if v := kv["sync.retries"]; v != "" { c.Sync.Retries = atoi(v) }
    if v := kv["sync.checksum"]; v != "" { c.Sync.Checksum = v }
    if v := kv["sync.cache_dir"]; v != "" { c.Sync.CacheDir = v }
    if v := kv["sync.bundle_format"]; v != "" { c.Sync.BundleFormat = v }
    if v := kv["log.level"]; v != "" { c.Log.Level = v }
    if v := kv["log.file"]; v != "" { c.Log.File = v }
    if v := kv["report.path"]; v != "" { c.Report.Path = v }
    if v := kv["nexus.url"]; v != "" { c.Nexus.URL = v }
    if v := kv["nexus.repo"]; v != "" { c.Nexus.Repo = v }
    if v := kv["nexus.auth.username"]; v != "" { c.Nexus.Auth.Username = v }
    if v := kv["nexus.auth.password"]; v != "" { c.Nexus.Auth.Password = v }
    return c
}

func ApplyEnv(c Config) (Config, error) {
    if v := os.Getenv("RS_SOURCE_TYPE"); v != "" { c.Source.Type = v }
    if v := os.Getenv("RS_SYNC_MODE"); v != "" { c.Sync.Mode = v }
    if v := os.Getenv("RS_CONCURRENCY"); v != "" { c.Sync.Concurrency = atoi(v) }
    if v := os.Getenv("RS_LOG_LEVEL"); v != "" { c.Log.Level = v }
    if v := os.Getenv("RS_NEXUS_URL"); v != "" { c.Nexus.URL = v }
    if v := os.Getenv("RS_NEXUS_REPO"); v != "" { c.Nexus.Repo = v }
    if v := os.Getenv("RS_NEXUS_USER"); v != "" { c.Nexus.Auth.Username = v }
    if v := os.Getenv("RS_NEXUS_PASS"); v != "" { c.Nexus.Auth.Password = v }
    return c, nil
}

func atoi(s string) int {
    n := 0
    for _, r := range s {
        if r < '0' || r > '9' { break }
        n = n*10 + int(r-'0')
    }
    return n
}

func Validate(c Config) error {
    if c.Source.Type == "" { return errors.New("source.type required") }
    if c.Sync.Concurrency <= 0 { c.Sync.Concurrency = 4 }
    if c.Sync.Retries < 0 { c.Sync.Retries = 3 }
    if c.Sync.Checksum == "" { c.Sync.Checksum = "sha256" }
    if c.Sync.BundleFormat == "" { c.Sync.BundleFormat = "tar.gz" }
    if c.Sync.CacheDir == "" { c.Sync.CacheDir = "./.reposync-cache" }
    if c.Log.Level == "" { c.Log.Level = "info" }
    return nil
}

func SplitPackages(s string) []string {
    if s == "" { return nil }
    p := strings.Split(s, ",")
    var out []string
    for _, x := range p {
        t := strings.TrimSpace(x)
        if t != "" { out = append(out, t) }
    }
    return out
}