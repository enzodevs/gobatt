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
	lock, err := Lock(Current)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range lock.Goldens {
		data, err := Files.ReadFile("batteries/chat/tests/internal/chat/testdata/" + name)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != want {
			t.Fatalf("golden %s: %v", name, err)
		}
	}
	for p, data := range files {
		if bytes.Contains(data, []byte("example.com/stack")) || bytes.Contains(data, []byte("@@")) {
			t.Fatal(p)
		}
	}
}

func TestModelAccessWithoutChat(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ai", "chat"} {
		order, err := Resolve(entries, []string{name})
		if err != nil {
			t.Fatal(err)
		}
		files, err := Render("example.test/split", "split", Current, order)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := files["internal/ai/models.go"]; !ok {
			t.Fatal("missing model access")
		}
		for _, path := range []string{"internal/chat/service.go", "internal/db/migrations/chat/00303_chat.sql", "tools/reducer/package.json"} {
			if _, ok := files[path]; ok != (name == "chat") {
				t.Fatalf("%s owns %s: %t", name, path, ok)
			}
		}
	}
}
