package packager

import (
    "archive/tar"
    "archive/zip"
    "compress/gzip"
    "io"
    "os"
    "path/filepath"
)

func TarGz(srcDir string, outPath string) error {
    f, err := os.Create(outPath)
    if err != nil { return err }
    gz := gzip.NewWriter(f)
    tw := tar.NewWriter(gz)
    err = filepath.Walk(srcDir, func(p string, info os.FileInfo, err error) error {
        if err != nil { return err }
        if info.IsDir() { return nil }
        rel, _ := filepath.Rel(srcDir, p)
        hdr, _ := tar.FileInfoHeader(info, "")
        hdr.Name = rel
        if err := tw.WriteHeader(hdr); err != nil { return err }
        rf, err := os.Open(p)
        if err != nil { return err }
        if _, err := io.Copy(tw, rf); err != nil { rf.Close(); return err }
        rf.Close()
        return nil
    })
    tw.Close()
    gz.Close()
    f.Close()
    return err
}

func Zip(srcDir string, outPath string) error {
    f, err := os.Create(outPath)
    if err != nil { return err }
    zw := zip.NewWriter(f)
    err = filepath.Walk(srcDir, func(p string, info os.FileInfo, err error) error {
        if err != nil { return err }
        if info.IsDir() { return nil }
        rel, _ := filepath.Rel(srcDir, p)
        w, err := zw.Create(rel)
        if err != nil { return err }
        rf, err := os.Open(p)
        if err != nil { return err }
        if _, err := io.Copy(w, rf); err != nil { rf.Close(); return err }
        rf.Close()
        return nil
    })
    zw.Close()
    f.Close()
    return err
}