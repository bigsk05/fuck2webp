package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"fuck2webp/internal/apperr"
	"fuck2webp/internal/cli"
)

// TestRootCommandBindsFlags checks that Cobra populates Config
func TestRootCommandBindsFlags(t *testing.T) {
	var gotArgs []string
	var gotCfg cli.Config
	cmd := newRootCommand(func(_ *cobra.Command, args []string, cfg cli.Config) error {
		gotArgs, gotCfg = args, cfg
		return nil
	})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"-q", "55", "--lossless", "-o", "/tmp/out", "-j", "2", "-r", "-v", "--overwrite", "in.png", "other.jpg"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	wantCfg := cli.Config{
		OutDir:    "/tmp/out",
		Quality:   55,
		Lossless:  true,
		Recursive: true,
		Overwrite: true,
		Workers:   2,
		Verbose:   true,
	}
	if gotCfg != wantCfg {
		t.Fatalf("cfg=%+v want=%+v", gotCfg, wantCfg)
	}
	if strings.Join(gotArgs, ",") != "in.png,other.jpg" {
		t.Fatalf("args=%v", gotArgs)
	}
}

// TestRootCommandValidation checks sentinel based argument validation
func TestRootCommandValidation(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"missing path", nil},
		{"quality out of range", []string{"-q", "101", "a.png"}},
		{"invalid workers", []string{"-j", "0", "a.png"}},
		{"unknown flag", []string{"--unknown", "a.png"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRootCommand(func(_ *cobra.Command, _ []string, _ cli.Config) error { return nil })
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()
			if err == nil {
				t.Fatal("expected an argument error")
			}
			if !errors.Is(err, apperr.ErrInvalidArgument) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

// TestRootCommandConvertsImage checks the command with the real workflow
func TestRootCommandConvertsImage(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.png")
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 50), G: uint8(y * 50), B: 128, A: 255})
		}
	}
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	outDir := filepath.Join(dir, "out")
	var stdout bytes.Buffer
	cmd := newRootCommand(cli.Run)
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{src, "--lossless", "-v", "-o", outDir})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute failed: %v\n%s", err, stdout.String())
	}
	dst := filepath.Join(outDir, "src.webp")
	if _, err := os.Stat(dst); err != nil {
		t.Fatalf("output not found: %v", err)
	}
	if !strings.Contains(stdout.String(), "[OK]") || !strings.Contains(stdout.String(), "success 1") {
		t.Fatalf("missing expected log: %s", stdout.String())
	}
}
