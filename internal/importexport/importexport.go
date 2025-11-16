package importexport

import (
    "archive/tar"
    "archive/zip"
    "compress/gzip"
    "io"
    "os"
    "path/filepath"
)

func ImportTarGz(bundle string, dest string) error {
    f, err := os.Open(bundle)
    if err != nil { return err }
    gz, err := gzip.NewReader(f)
    if err != nil { f.Close(); return err }
    tr := tar.NewReader(gz)
    for {
        hdr, err := tr.Next()
        if err != nil { break }
        p := filepath.Join(dest, hdr.Name)
        if hdr.FileInfo().IsDir() { os.MkdirAll(p, 0755); continue }
        if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil { return err }
        of, err := os.Create(p)
        if err != nil { return err }
        if _, err := io.Copy(of, tr); err != nil { of.Close(); return err }
        of.Close()
    }
    gz.Close()
    f.Close()
    return nil
}

func ImportZip(bundle string, dest string) error {
    r, err := zip.OpenReader(bundle)
    if err != nil { return err }
    defer r.Close()
    for _, f := range r.File {
        p := filepath.Join(dest, f.Name)
        if f.FileInfo().IsDir() { os.MkdirAll(p, 0755); continue }
        if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil { return err }
        rc, err := f.Open()
        if err != nil { return err }
        of, err := os.Create(p)
        if err != nil { rc.Close(); return err }
        if _, err := io.Copy(of, rc); err != nil { of.Close(); rc.Close(); return err }
        of.Close()
        rc.Close()
    }
    return nil
}