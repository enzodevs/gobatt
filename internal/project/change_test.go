package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThreeWay(t *testing.T) {
	for _, tc := range []struct {
		base, local, next, want string
		conflict                bool
	}{{"a", "a", "b", "b", false}, {"a", "local", "a", "local", false}, {"base\n", "mine\n", "theirs\n", "<<<<<<<", true}, {"a\nmiddle\nb\n", "A\nmiddle\nb\n", "a\nmiddle\nB\n", "A\nmiddle\nB", false}} {
		b, c, err := merge(t.Context(), "file", []byte(tc.base), []byte(tc.local), []byte(tc.next))
		if err != nil || c != tc.conflict || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s: %t %v", b, c, err)
		}
	}
}

func TestReconcilePreservesUsersAndData(t *testing.T) {
	dir := t.TempDir()
	old := map[string]string{"AGENTS.md": "base", "go.mod": "module example.test/app\n\ngo 1.27.4\n\nrequire example.test/mod v1.0.0\n", "internal/db/migrations/one/00100_test.sql": "SELECT 1;", "internal/one/code.go": "package one"}
	for name, data := range old {
		for _, p := range []string{name, ".gobatt/base/" + name} {
			if err := write(dir, p, []byte(data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := write(dir, "AGENTS.md", []byte("user")); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "go.mod", []byte(strings.ReplaceAll(old["go.mod"], "v1.0.0", "v1.2.0"))); err != nil {
		t.Fatal(err)
	}
	conflicts, err := reconcile(t.Context(), dir, map[string][]byte{"AGENTS.md": []byte("base"), "go.mod": []byte(old["go.mod"])})
	if err != nil || len(conflicts) > 0 {
		t.Fatal(conflicts, err)
	}
	for name, want := range map[string]string{"AGENTS.md": "user", "go.mod": "v1.2.0", "internal/db/migrations/one/00100_test.sql": "SELECT 1;"} {
		data, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil || !strings.Contains(string(data), want) {
			t.Fatal(name, e, string(data))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "internal", "one", "code.go")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
