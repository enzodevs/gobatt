package project

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/enzodevs/gobatt/internal/catalog"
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

func TestDoctorReportsLocalModifications(t *testing.T) {
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/local", []string{"ai", "jobs"}); err != nil {
		t.Fatal(err)
	}
	const jobs = "internal/jobs/jobs.go"
	for _, p := range []string{jobs, "cmd/server/app.go", "internal/product/service.go"} {
		if err := write(dir, p, []byte("package product")); err != nil {
			t.Fatal(err)
		}
	}
	summary, err := Doctor(t.Context(), dir)
	if err != nil || !strings.Contains(summary, "local modification: "+jobs) || strings.Contains(summary, "cmd/server/app.go") || strings.Contains(summary, "internal/product") {
		t.Fatalf("unexpected local modifications: %s, %v", summary, err)
	}
	for _, p := range []string{"internal/ai/agent.go", "internal/ai/models.go", "internal/ai/config.go", "internal/ai/fake.go", "internal/ai/example.go", "internal/uistream/stream.go"} {
		if err := write(dir, p, []byte("package product")); err != nil {
			t.Fatal(err)
		}
	}
	summary, err = Doctor(t.Context(), dir)
	if err != nil || strings.Count(summary, "local modification: ") != 5 || !strings.Contains(summary, "2 more local modifications") {
		t.Fatalf("unbounded local modifications: %s, %v", summary, err)
	}
}

func TestDoctorNamesUntestedCombination(t *testing.T) {
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/matrix", []string{"jobs", "web"}); err != nil {
		t.Fatal(err)
	}
	summary, err := Doctor(t.Context(), dir)
	if err != nil || !strings.Contains(summary, "outside the published acceptance matrix: jobs, web") || !strings.Contains(summary, "gobatt check") {
		t.Fatal(summary, err)
	}
	// One published row installs every battery, so only a smaller matrix leaves a pair untested.
	label := matrixCoverage([]string{"jobs", "mail", "web"}, [][]string{{"jobs", "mail"}, {"mail", "web"}})
	if !strings.Contains(label, "pairs absent from published rows: jobs + web;") {
		t.Fatal(label)
	}
}

func TestRefusesProjectsBelowTheUpgradeFloor(t *testing.T) {
	for version, ok := range map[string]bool{"0.1.10": false, "0.2.9": true, catalog.Version: true} {
		_, err := parseManifest([]byte(`module = "example.test/app"
app = "app"
gobatt_version = "` + version + `"
lockset = "` + catalog.Current + `"
`))
		if (err == nil) != ok {
			t.Fatalf("version %s: %v", version, err)
		}
	}
}
