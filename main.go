// Command fuck2webp converts images to WebP in bulk
package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"

	"fuck2webp/internal/apperr"
	"fuck2webp/internal/cli"
	"fuck2webp/internal/convert"
)

// main runs the command line converter
func main() {
	cmd := newRootCommand(cli.Run)
	err := cmd.Execute()
	if err == nil {
		return
	}
	if errors.Is(err, apperr.ErrConversionFailed) {
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, err)
	if errors.Is(err, apperr.ErrInvalidArgument) {
		fmt.Fprintln(os.Stderr)
		fmt.Fprint(os.Stderr, cmd.UsageString())
		os.Exit(2)
	}
	os.Exit(1)
}

// newRootCommand builds the Cobra command for the converter
func newRootCommand(run func(*cobra.Command, []string, cli.Config) error) *cobra.Command {
	var cfg cli.Config

	cmd := &cobra.Command{
		Use:   "fuck2webp [flags] <file-or-dir>...",
		Short: "convert images to WebP in bulk",
		Long: `convert png jpg jpeg bmp tif tiff inputs to webp
directory input processes the current level by default
use --recursive to include subdirectories
hidden files and directories are skipped
colliding outputs get the source extension in the name
options may appear before or after paths`,
		Example: `  fuck2webp --lossless photo.png
  fuck2webp -q 85 -o ./webp ./photos
  fuck2webp -r -j 4 --overwrite -v ./images`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return apperr.WithContext(apperr.ErrInvalidArgument, "missing input path")
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfg.Quality < 0 || cfg.Quality > 100 {
				return apperr.WithContext(apperr.ErrInvalidArgument, "quality must be between 0 and 100")
			}
			if cfg.Workers < 1 {
				return apperr.WithContext(apperr.ErrInvalidArgument, "workers must be greater than zero")
			}
			return run(cmd, args, cfg)
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&cfg.OutDir, "out", "o", "", "output directory or output file")
	flags.Float64VarP(&cfg.Quality, "quality", "q", float64(convert.DefaultQuality), "lossy quality from 0 to 100")
	flags.BoolVar(&cfg.Lossless, "lossless", false, "use lossless encoding")
	flags.BoolVarP(&cfg.Recursive, "recursive", "r", false, "include subdirectories")
	flags.BoolVar(&cfg.Overwrite, "overwrite", false, "replace existing output files")
	flags.IntVarP(&cfg.Workers, "workers", "j", runtime.NumCPU(), "number of conversion workers")
	flags.BoolVarP(&cfg.Verbose, "verbose", "v", false, "log each converted file")
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return apperr.WithContext(apperr.Wrap(apperr.ErrInvalidArgument, err), err.Error())
	})
	return cmd
}
