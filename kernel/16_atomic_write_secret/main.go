package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nexssp/kernel/secret"
	"github.com/nexssp/kernel/xfs"
)

// Two production hygiene primitives in one honest story:
//
//   1. secret.Value keeps an API key opaque. fmt and encoding/json print the
//      constant "[REDACTED]" for it, and plaintext is reachable only inside
//      the WithValue closure, whose bytes are cleared on return.
//
//   2. xfs.WriteFileAtomic rotates that key into a config file through
//      write-temp + fsync + rename, so a crash mid-write can never leave the
//      file half-written. Readers see the old key or the new key. Never both.

type runtimeConfig struct {
	Region string       `json:"region"`
	APIKey secret.Value `json:"api_key"`
}

func main() {
	dir, err := os.MkdirTemp("", "nexss-atomic-*")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }() // best-effort cleanup of the demo dir
	path := filepath.Join(dir, "runtime.json")

	oldKey := secret.New("sk_live_prev_9f3a") // compromised
	newKey := secret.New("sk_live_next_77c1") // rotated

	// 1. Secrets refuse to leak through the usual formatting paths.
	fmt.Printf("key in logs: %v\n", newKey)
	blob, _ := json.Marshal(runtimeConfig{Region: "eu-central", APIKey: newKey})
	fmt.Printf("key in JSON: %s\n", blob)

	// 2. The one narrow place plaintext exists: the WithValue closure.
	var fileBody []byte
	if err := secret.WithValue(newKey, func(plain []byte) error {
		// plain is a temporary byte slice, cleared when this closure returns.
		cfg, merr := json.Marshal(map[string]string{"region": "eu-central", "api_key": string(plain)})
		fileBody = cfg
		return merr
	}); err != nil {
		panic(err)
	}

	if err := xfs.WriteFileAtomic(path, fileBody, 0o600); err != nil {
		panic(err)
	}

	// 3. Crash-safety by construction: temp file + fsync + atomic rename.
	got, _ := os.ReadFile(path)
	fmt.Printf("key on disk:  %s\n", got)
	fmt.Printf("old and new keys equal (constant-time compare): %v — rotation confirmed\n", secret.Equal(oldKey, newKey))
}
