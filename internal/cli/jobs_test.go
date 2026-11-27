package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"fuck2webp/internal/apperr"
)

// TestCollectJobsSingleFileToDir checks output naming for a single file
func TestCollectJobsSingleFileToDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "photo.PNG")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	jobs, skipped, errs := collectJobs([]string{src}, Config{OutDir: out})
	if len(errs) != 0 || len(skipped) != 0 || len(jobs) != 1 {
		t.Fatalf("jobs=%v skipped=%v errs=%v", jobs, skipped, errs)
	}
	if want := filepath.Join(out, "photo.webp"); jobs[0].dst != want {
		t.Fatalf("dst = %s, want %s", jobs[0].dst, want)
	}
}

// TestCollectJobsCollision checks that same stem inputs get distinct outputs
func TestCollectJobsCollision(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	if err := os.Mkdir(in, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.png", "a.jpg", "a.tif"} {
		if err := os.WriteFile(filepath.Join(in, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "out")
	jobs, _, errs := collectJobs([]string{in}, Config{OutDir: out})
	if len(errs) != 0 || len(jobs) != 3 {
		t.Fatalf("jobs=%v errs=%v", jobs, errs)
	}
	seen := make(map[string]bool)
	for _, j := range jobs {
		if seen[j.dst] {
			t.Fatalf("duplicate destination: %s", j.dst)
		}
		seen[j.dst] = true
	}
	for _, want := range []string{"a.png.webp", "a.jpg.webp", "a.tif.webp"} {
		if !seen[filepath.Join(out, want)] {
			t.Fatalf("missing destination %s", want)
		}
	}
}

// TestCollectJobsMultiInputs checks output prefixes for multiple inputs
func TestCollectJobsMultiInputs(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.png")
	b := filepath.Join(dir, "b.jpg")
	for _, p := range []string{a, b} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "out")
	jobs, _, errs := collectJobs([]string{a, b}, Config{OutDir: out})
	if len(errs) != 0 || len(jobs) != 2 {
		t.Fatalf("jobs=%v errs=%v", jobs, errs)
	}
	wantA := filepath.Join(out, "a", "a.webp")
	wantB := filepath.Join(out, "b", "b.webp")
	if jobs[0].dst != wantA || jobs[1].dst != wantB {
		t.Fatalf("dst=%s,%s want=%s,%s", jobs[0].dst, jobs[1].dst, wantA, wantB)
	}
}

// TestCollectJobsUnsupportedFormat checks the wrapped unsupported format error
func TestCollectJobsUnsupportedFormat(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.gif")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, errs := collectJobs([]string{src}, Config{})
	if len(errs) != 1 {
		t.Fatalf("errs=%v", errs)
	}
	if !errors.Is(errs[0], apperr.ErrUnsupportedFormat) {
		t.Fatalf("unexpected error: %v", errs[0])
	}
}
