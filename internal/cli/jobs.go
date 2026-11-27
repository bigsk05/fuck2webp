package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"fuck2webp/internal/apperr"
	"fuck2webp/internal/convert"
)

// job describes one source and destination pair
type job struct {
	src string
	dst string
}

// resultStatus identifies the outcome of a conversion
type resultStatus int

const (
	statusOK resultStatus = iota
	statusFail
)

// result records the outcome of one conversion
type result struct {
	job     job
	status  resultStatus
	err     error
	inSize  int64
	outSize int64
}

// collectJobs builds conversion jobs from inputs
func collectJobs(inputs []string, cfg Config) ([]job, []string, []error) {
	var (
		jobs    []job
		skipped []string
		errs    []error
	)

	singleOut := singleFileOutput(inputs, cfg)
	multi := len(inputs) > 1 && !singleOut
	for _, input := range inputs {
		info, err := os.Stat(input)
		if err != nil {
			errs = append(errs, apperr.WithResourceID(apperr.Wrap(apperr.ErrInput, err), input))
			continue
		}
		if info.IsDir() {
			dirJobs, dirErrs := collectDirJobs(filepath.Clean(input), cfg, multi)
			jobs = append(jobs, dirJobs...)
			errs = append(errs, dirErrs...)
			continue
		}
		fileJob, err := makeFileJob(input, cfg, singleOut, multi)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		jobs = append(jobs, fileJob)
	}

	resolveCollisions(jobs)
	jobs, skipped = removeExistingOutputs(jobs, cfg.Overwrite, skipped)
	return jobs, skipped, errs
}

// collectDirJobs builds conversion jobs for files below root
func collectDirJobs(root string, cfg Config, multi bool) ([]job, []error) {
	var (
		jobs []job
		errs []error
	)

	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == root {
				return nil
			}
			if !cfg.Recursive || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !convert.SupportedExt(filepath.Ext(d.Name())) {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = changeExt(rel, ".webp")
		if multi {
			rel = filepath.Join(filepath.Base(root), rel)
		}
		dst := rel
		if cfg.OutDir != "" {
			dst = filepath.Join(cfg.OutDir, rel)
		}
		jobs = append(jobs, job{src: path, dst: dst})
		return nil
	})
	if walkErr != nil {
		errs = append(errs, apperr.WithResourceID(apperr.Wrap(apperr.ErrWalk, walkErr), root))
	}
	return jobs, errs
}

// makeFileJob builds a conversion job for one input file
func makeFileJob(input string, cfg Config, singleOut, multi bool) (job, error) {
	ext := filepath.Ext(input)
	if !convert.SupportedExt(ext) {
		return job{}, apperr.WithResourceID(
			apperr.WithContext(apperr.ErrUnsupportedFormat, "unsupported input format"),
			input,
		)
	}

	var dst string
	switch {
	case singleOut:
		dst = cfg.OutDir
	case cfg.OutDir != "":
		base := filepath.Base(input)
		name := changeExt(base, ".webp")
		if multi {
			name = filepath.Join(strings.TrimSuffix(base, ext), name)
		}
		dst = filepath.Join(cfg.OutDir, name)
	default:
		dst = changeExt(input, ".webp")
	}
	return job{src: input, dst: dst}, nil
}

// singleFileOutput reports whether OutDir names the output file
func singleFileOutput(inputs []string, cfg Config) bool {
	return cfg.OutDir != "" && len(inputs) == 1 && !isDir(inputs[0]) && strings.EqualFold(filepath.Ext(cfg.OutDir), ".webp")
}

// isDir reports whether path is an existing directory
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// resolveCollisions gives colliding outputs distinct names
func resolveCollisions(jobs []job) {
	groups := make(map[string][]int)
	for i, j := range jobs {
		key := filepath.Clean(j.dst)
		groups[key] = append(groups[key], i)
	}
	for _, indexes := range groups {
		if len(indexes) < 2 {
			continue
		}
		for _, idx := range indexes {
			ext := strings.TrimPrefix(filepath.Ext(jobs[idx].src), ".")
			if ext == "" {
				continue
			}
			jobs[idx].dst = changeExt(jobs[idx].dst, "."+ext+".webp")
		}
	}
}

// removeExistingOutputs drops jobs whose output already exists
func removeExistingOutputs(jobs []job, overwrite bool, skipped []string) ([]job, []string) {
	if overwrite {
		return jobs, skipped
	}
	kept := jobs[:0]
	for _, j := range jobs {
		if _, err := os.Stat(j.dst); err == nil {
			skipped = append(skipped, j.dst)
			continue
		}
		kept = append(kept, j)
	}
	return kept, skipped
}

// changeExt replaces the extension of path
func changeExt(path, ext string) string {
	return strings.TrimSuffix(path, filepath.Ext(path)) + ext
}
