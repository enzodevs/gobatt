package catalog

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestCoreTemplate(t *testing.T) {
	files, err := Render("example.test/app", "Core", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range trustedPaths {
		sum := fmt.Sprintf("%x  %s", sha256.Sum256(files[path]), path)
		if !bytes.Contains(files[".guardrails/SHA256SUMS"], []byte(sum)) {
			t.Fatal(path)
		}
	}
	for p, data := range files {
		if bytes.Contains(data, []byte("example.com/stack")) || bytes.Contains(data, []byte("@@")) {
			t.Fatal(p)
		}
	}
}
