package maven

import (
    "encoding/xml"
    "fmt"
    "io"
    "net/http"
    "path"
    "strings"
    "reposync/internal/config"
    "reposync/internal/handlers"
    "reposync/internal/types"
)

type Handler struct { cfg config.Config }

func New(cfg config.Config) *Handler { return &Handler{cfg: cfg} }

type metadata struct {
    XMLName xml.Name `xml:"metadata"`
    Versioning struct {
        Versions struct {
            Version []string `xml:"version"`
        } `xml:"versions"`
        Latest string `xml:"latest"`
    } `xml:"versioning"`
}

func (h *Handler) DiscoverUpdates(state types.SyncState) ([]types.PackageInfo, error) {
    var out []types.PackageInfo
    for _, ga := range h.cfg.Source.Packages {
        parts := strings.Split(ga, ":")
        if len(parts) != 2 { continue }
        g := strings.ReplaceAll(parts[0], ".", "/")
        a := parts[1]
        base := strings.TrimRight(h.cfg.Source.Primary, "/") + "/" + g + "/" + a + "/"
        md, err := fetchMetadata(base + "maven-metadata.xml")
        if err != nil { continue }
        for _, v := range md.Versioning.Versions.Version {
            key := ga
            me := state.Manifest[key]
            if me.Version == "" || me.Version != v {
                jar := path.Join(g, a, v, a+"-"+v+".jar")
                pom := path.Join(g, a, v, a+"-"+v+".pom")
                out = append(out, types.PackageInfo{Name: ga, Version: v, Filename: jar, URL: strings.TrimRight(h.cfg.Source.Primary, "/") + "/" + jar})
                out = append(out, types.PackageInfo{Name: ga, Version: v, Filename: pom, URL: strings.TrimRight(h.cfg.Source.Primary, "/") + "/" + pom})
            }
        }
    }
    return out, nil
}

func (h *Handler) ResolvePackage(pi types.PackageInfo) (handlers.ResolvedURL, error) {
    return handlers.ResolvedURL{URL: pi.URL}, nil
}

func (h *Handler) Verify(pi types.PackageInfo, path string) error { return nil }

func fetchMetadata(u string) (metadata, error) {
    var m metadata
    resp, err := http.Get(u)
    if err != nil { return m, err }
    defer resp.Body.Close()
    if resp.StatusCode != 200 { return m, fmt.Errorf("http %d", resp.StatusCode) }
    b, err := io.ReadAll(resp.Body)
    if err != nil { return m, err }
    if err := xml.Unmarshal(b, &m); err != nil { return m, err }
    return m, nil
}