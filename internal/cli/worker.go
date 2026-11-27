package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"

	"fuck2webp/internal/apperr"
	"fuck2webp/internal/convert"
)

// runJobs converts jobs concurrently
func runJobs(jobs []job, cfg Config) []result {
	results := make([]result, len(jobs))
	if len(jobs) == 0 {
		return results
	}

	workers := cfg.Workers
	if workers < 1 {
		workers = 1
	}
	if workers > len(jobs) {
		workers = len(jobs)
	}
	indexes := make(chan int, workers*2)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range indexes {
				results[idx] = process(jobs[idx], cfg)
			}
		}()
	}
	for i := range jobs {
		indexes <- i
	}
	close(indexes)
	wg.Wait()
	return results
}

// process converts one job and records its result
func process(j job, cfg Config) result {
	r := result{job: j}

	in, err := os.Open(j.src)
	if err != nil {
		r.status, r.err = statusFail, apperr.WithResourceID(apperr.Wrap(apperr.ErrInput, err), j.src)
		return r
	}
	defer in.Close()
	if info, err := in.Stat(); err == nil {
		r.inSize = info.Size()
	}

	var buf bytes.Buffer
	opts := convert.Options{
		Lossless: cfg.Lossless,
		Quality:  float32(cfg.Quality),
	}
	if err := convert.Convert(in, filepath.Ext(j.src), &buf, opts); err != nil {
		r.status, r.err = statusFail, apperr.WithResourceID(err, j.src)
		return r
	}
	if err := writeAtomic(j.dst, buf.Bytes()); err != nil {
		r.status, r.err = statusFail, apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), j.dst)
		return r
	}

	r.outSize = int64(buf.Len())
	r.status = statusOK
	return r
}

// writeAtomic writes data through a temporary file
func writeAtomic(dst string, data []byte) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), dir)
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(dst)+".tmp-*")
	if err != nil {
		return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), dir)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), tmpName)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), tmpName)
	}
	if err := tmp.Close(); err != nil {
		return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), tmpName)
	}
	if err := os.Rename(tmpName, dst); err != nil {
		// retry after removing an existing destination
		if rmErr := os.Remove(dst); rmErr != nil {
			return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), dst)
		}
		if err := os.Rename(tmpName, dst); err != nil {
			return apperr.WithResourceID(apperr.Wrap(apperr.ErrOutput, err), dst)
		}
	}
	return nil
}
