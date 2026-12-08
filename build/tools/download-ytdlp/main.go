package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

const version = "2026.08.19"

type artifact struct {
	name string
	hash string
}

var artifacts = map[string]artifact{
	"windows/amd64": {name: "yt-dlp.exe", hash: "66674953fe251b89f4d08c5f0e35e0728679bd67ab3d7d05c0562af101dd3e7a"},
	"windows/arm64": {name: "yt-dlp_arm64.exe", hash: "05b438997bafc3affdfda9d041353c9d73e04dc842207254b655b0887c4445b0"},
	"darwin/amd64":  {name: "yt-dlp_macos", hash: "0f192b7ec147ab6288885d6351d9ab67367640029b4377576ef46dd79cf7b202"},
	"darwin/arm64":  {name: "yt-dlp_macos", hash: "0f192b7ec147ab6288885d6351d9ab67367640029b4377576ef46dd79cf7b202"},
	"linux/amd64":   {name: "yt-dlp_linux", hash: "58162f9bfdc27458ea47bfcb311cf47028f17d8154a8bf7d689861d46399230a"},
	"linux/arm64":   {name: "yt-dlp_linux_aarch64", hash: "b16e4dab368a816cd05d477d698a605a6ae87ccee1c8ffd38fa21d7254141fcc"},
}

func main() {
	targetOS := flag.String("os", runtime.GOOS, "target operating system")
	targetArch := flag.String("arch", runtime.GOARCH, "target architecture")
	output := flag.String("output", "", "output file")
	flag.Parse()

	item, exists := artifacts[*targetOS+"/"+*targetArch]
	if !exists {
		fatalf("yt-dlp is not configured for %s/%s", *targetOS, *targetArch)
	}
	if *output == "" {
		name := "yt-dlp"
		if *targetOS == "windows" {
			name += ".exe"
		}
		*output = filepath.Join("bin", name)
	}
	if matchesHash(*output, item.hash) {
		fmt.Printf("yt-dlp %s already available at %s\n", version, *output)
		return
	}

	address := fmt.Sprintf("https://github.com/yt-dlp/yt-dlp/releases/download/%s/%s", version, item.name)
	response, err := http.Get(address)
	if err != nil {
		fatalf("download yt-dlp: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		fatalf("download yt-dlp: %s", response.Status)
	}
	if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
		fatalf("create output directory: %v", err)
	}
	temporary := *output + ".download"
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		fatalf("create temporary file: %v", err)
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(file, hasher), response.Body)
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(temporary)
		fatalf("write yt-dlp: %v %v", copyErr, closeErr)
	}
	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if actualHash != item.hash {
		_ = os.Remove(temporary)
		fatalf("yt-dlp checksum mismatch: got %s", actualHash)
	}
	if err := os.Chmod(temporary, 0o755); err != nil {
		_ = os.Remove(temporary)
		fatalf("make yt-dlp executable: %v", err)
	}
	if err := os.Rename(temporary, *output); err != nil {
		_ = os.Remove(temporary)
		fatalf("install yt-dlp: %v", err)
	}
	fmt.Printf("installed yt-dlp %s at %s\n", version, *output)
}

func matchesHash(path, expected string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = file.Close() }()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return false
	}
	return hex.EncodeToString(hasher.Sum(nil)) == expected
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
