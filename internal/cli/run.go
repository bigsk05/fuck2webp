package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"fuck2webp/internal/apperr"
)

// Run converts all inputs described by args and cfg
func Run(cmd *cobra.Command, args []string, cfg Config) error {
	out := cmd.OutOrStdout()
	errOut := cmd.ErrOrStderr()

	jobs, skipped, errs := collectJobs(args, cfg)
	writeCollectErrors(errOut, errs)

	results := runJobs(jobs, cfg)
	successes, failures := reportResults(out, errOut, results, skipped, cfg)
	fmt.Fprintf(out, "converted: success %d, failed %d, skipped %d\n", successes, failures, len(skipped))
	if failures > 0 {
		return apperr.ErrConversionFailed
	}
	return nil
}

// writeCollectErrors reports errors found while building jobs
func writeCollectErrors(errOut io.Writer, errs []error) {
	for _, err := range errs {
		fmt.Fprintf(errOut, "[FAIL] %s\n", err)
	}
}

// reportResults logs conversion results and returns success and failure counts
func reportResults(out, errOut io.Writer, results []result, skipped []string, cfg Config) (int, int) {
	var successes, failures int
	for _, r := range results {
		if r.status == statusOK {
			successes++
			if cfg.Verbose {
				fmt.Fprintf(out, "[OK] %s -> %s (%s -> %s, %s)\n",
					r.job.src, r.job.dst, humanSize(r.inSize), humanSize(r.outSize),
					encodingLabel(cfg.Lossless, float32(cfg.Quality)))
			}
			continue
		}
		failures++
		fmt.Fprintf(errOut, "[FAIL] %s\n", r.err)
	}
	if cfg.Verbose {
		for _, path := range skipped {
			fmt.Fprintf(out, "[SKIP] %s exists, use --overwrite to replace\n", path)
		}
	}
	return successes, failures
}
