package project

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorAndCheckReportMisplacedProductSQL(t *testing.T) {
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/owner", []string{"auth-password"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Change(t.Context(), dir, "auth-password", false, false, false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, destination string }{
		{"internal/db/migrations/core/00002_bookmarks.sql", "internal/db/migrations/app"},
		{"internal/db/queries/core/bookmarks.sql", "internal/db/queries/app"},
		{"internal/db/migrations/auth-password/local.sql", "internal/db/migrations/app"},
		{"internal/db/queries/auth-password/nested/local.sql", "internal/db/queries/app"},
	} {
		if err := write(dir, tc.path, []byte("-- product SQL")); err != nil {
			t.Fatal(err)
		}
		_, doctorErr := Doctor(t.Context(), dir)
		for _, err := range []error{doctorErr, Check(t.Context(), dir)} {
			if Code(err) != 3 || !strings.Contains(err.Error(), tc.path) || !strings.Contains(err.Error(), tc.destination) {
				t.Fatalf("%s: expected actionable ownership finding, got %v", tc.path, err)
			}
		}
		if err := removeFile(dir, tc.path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Doctor(t.Context(), dir); err != nil {
		t.Fatalf("legitimate retained migration: %v", err)
	}
}
