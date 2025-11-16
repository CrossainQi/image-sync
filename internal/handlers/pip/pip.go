package pip

import (
    "fmt"
    "io"
    "net/http"
    "regexp"
    "strings"
    "reposync/internal/config"
    "reposync/internal/handlers"
    "reposync/internal/types"
)

type Handler struct {
    cfg config.Config
}

func New(cfg config.Config) *Handler {
    return &Handler{cfg: cfg}
}

func (h *Handler) DiscoverUpdates(state types.SyncState) ([]types.PackageInfo, error) {
    var out []types.PackageInfo
    for _, name := range h.cfg.Source.Packages {
        url := strings.TrimRight(h.cfg.Source.Primary, "/") + "/simple/" + strings.ToLower(name) + "/"
        body, err := get(url)
        if err != nil { continue }
        links := parseLinks(body)
        for _, l := range links {
            if !strings.Contains(l.href, name) { continue }
            ver := versionFromFilename(l.text)
            if ver == "" { continue }
            key := name
            me := state.Manifest[key]
            alg, sum := checksumFromHref(l.href)
            if me.Version == "" || me.Version != ver || (sum != "" && me.Checksum != sum) {
                out = append(out, types.PackageInfo{
                    Name: name,
                    Version: ver,
                    Filename: l.text,
                    URL: l.href,
                    Checksum: sum,
                    ChecksumAlg: alg,
                })
            }
        }
    }
    return out, nil
}

func (h *Handler) ResolvePackage(pi types.PackageInfo) (handlers.ResolvedURL, error) {
    return handlers.ResolvedURL{URL: pi.URL}, nil
}

func (h *Handler) Verify(pi types.PackageInfo, path string) error {
    return nil
}

type link struct{ href string; text string }

func get(u string) (string, error) {
    resp, err := http.Get(u)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode != 200 { return "", fmt.Errorf("http %d", resp.StatusCode) }
    b, err := io.ReadAll(resp.Body)
    if err != nil { return "", err }
    return string(b), nil
}

var reA = regexp.MustCompile(`<a[^>]*href="([^"]+)"[^>]*>([^<]+)</a>`)

func parseLinks(html string) []link {
    ms := reA.FindAllStringSubmatch(html, -1)
    var out []link
    for _, m := range ms {
        out = append(out, link{href: m[1], text: m[2]})
    }
    return out
}

func versionFromFilename(fn string) string {
    s := fn
    s = strings.TrimSuffix(s, ".whl")
    s = strings.TrimSuffix(s, ".tar.gz")
    parts := strings.Split(s, "-")
    if len(parts) >= 2 { return parts[1] }
    return ""
}

func checksumFromHref(href string) (string, string) {
    if i := strings.Index(href, "#sha256="); i >= 0 { return "sha256", href[i+8:] }
    if i := strings.Index(href, "#sha512="); i >= 0 { return "sha512", href[i+8:] }
    return "", ""
}