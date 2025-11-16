package util

import (
    "crypto/sha256"
    "crypto/sha512"
    "encoding/hex"
    "io"
    "os"
)

func VerifyFile(path string, alg string, expect string) (bool, error) {
    f, err := os.Open(path)
    if err != nil { return false, err }
    defer f.Close()
    switch alg {
    case "sha512":
        h := sha512.New()
        if _, err := io.Copy(h, f); err != nil { return false, err }
        return hex.EncodeToString(h.Sum(nil)) == expect, nil
    default:
        h := sha256.New()
        if _, err := io.Copy(h, f); err != nil { return false, err }
        return hex.EncodeToString(h.Sum(nil)) == expect, nil
    }
}