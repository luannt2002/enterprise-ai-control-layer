package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"sync"
)

var buildVersion string

const binHashPrefix = "bin-sha256:"

func pickCodeVersion(linked string, bi *debug.BuildInfo, selfHash func() (string, error)) string {
	if v := strings.TrimSpace(linked); v != "" {
		return v
	}
	if bi != nil {
		rev, dirty := "", false
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				rev = s.Value
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
		if rev != "" {
			if dirty {
				rev += "+dirty"
			}
			return rev
		}
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	if sum, err := selfHash(); err == nil && sum != "" {
		return binHashPrefix + sum
	}
	return "(unknown)"
}

func selfSHA256() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

var codeVersionOnce = sync.OnceValue(func() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		bi = nil
	}
	return pickCodeVersion(buildVersion, bi, selfSHA256)
})

func buildRevision() string { return codeVersionOnce() }
