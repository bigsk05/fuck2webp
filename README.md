# fuck2webp

[简体中文](README.zh-CN.md)

Batch image converter that writes WebP files from common raster inputs.

## Features

- Input formats: `.png`, `.jpg`, `.jpeg`, `.bmp`, `.tif`, `.tiff` (case-insensitive)
- Output formats: VP8 lossy WebP or VP8L lossless WebP
- Lossy quality from 0 to 100 with `-q / --quality` (default 80)
- Multiple files and directories in one run, with configurable worker count
- Directory traversal of the current level by default, or subdirectories with `-r / --recursive`
- EXIF Orientation applied to JPEG and TIFF inputs
- Collision-safe output names and writes through a temporary file
- Existing outputs skipped unless `--overwrite` is set

## Requirements

- Go 1.27.4 or newer, as declared in `go.mod`
- No cgo or external C compiler; all dependencies are pure Go and cross-compile cleanly

## Build

From the repository root:

```bash
go vet ./...
go test ./...
go build -o fuck2webp .
```

The binary is written to `./fuck2webp`.

### Cross-compilation

No C toolchain is needed, so any Go target can be built with `CGO_ENABLED=0`:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o fuck2webp-linux-amd64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o fuck2webp-windows-amd64.exe .
```

## Usage

Options may appear before or after input paths.

```bash
fuck2webp [flags] <file-or-dir>...
```

### Flags

| Flag | Description |
| --- | --- |
| `-h, --help` | show help |
| `-o, --out string` | output directory or output file |
| `-q, --quality float` | lossy quality from 0 to 100 (default 80) |
| `--lossless` | use lossless encoding |
| `-r, --recursive` | include subdirectories |
| `--overwrite` | replace existing output files |
| `-j, --workers int` | number of conversion workers (default CPU count) |
| `-v, --verbose` | log each converted file |

`--quality` is not used when `--lossless` is set.

### Examples

```bash
# Convert one file in place
fuck2webp --lossless photo.png

# Batch convert with lossy quality 85 into ./webp
fuck2webp -q 85 -o ./webp ./photos

# Recursive scan, four workers, overwrite and verbose logging
fuck2webp -r -j 4 --overwrite -v ./images

# Write a single file to an explicit .webp path
fuck2webp -o ./out.webp ./photo.jpg

# Mix files and directories, with flags after paths
fuck2webp ./photo.png ./photos --lossless -v
```

### Output naming

| Input | Command | Output |
| --- | --- | --- |
| `photo.png` | `fuck2webp photo.png` | `photo.webp` |
| `photo.png` | `fuck2webp -o art.webp photo.png` | `art.webp` |
| `photo.png` | `fuck2webp -o out photo.png` | `out/photo.webp` |
| `a.png`, `b.jpg` | `fuck2webp -o out a.png b.jpg` | `out/a/a.webp`, `out/b/b.webp` |
| `a.png`, `a.jpg` | `fuck2webp -o out a.png a.jpg` | `out/a/a.png.webp`, `out/a/a.jpg.webp` |
| `photos/` | `fuck2webp -o out photos/` | `out/<relative path>.webp` |

With multiple inputs and an output directory, each input gets a subdirectory named after its source stem. If two outputs would share the same name, the original extension is added to keep them distinct. Hidden files and hidden directories are always skipped.

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | all jobs succeeded |
| `1` | conversion failure or runtime error |
| `2` | argument error, with usage printed |

Partial failures also exit with `1`. The summary line reports counts as `converted: success N, failed N, skipped N`.

## Development

Errors are represented by sentinels in `internal/apperr`; wrappers attach structured context and resource IDs and support `errors.Is` / `errors.As`. The CLI reports each error once and maps it to an exit code in `main.go`.

```text
main.go             Cobra command, argument validation and exit code mapping
internal/cli        job collection, concurrent conversion, atomic writes and reporting
internal/convert    decoding, EXIF orientation and WebP encoding
internal/apperr     sentinel errors and structured wrappers
```

## Limitations

- CMYK JPEG inputs are not supported by the Go JPEG decoder
- Multi-page TIFF inputs use the first page only
- EXIF Orientation is applied only to JPEG and TIFF inputs
- Output is always WebP, with no conversion back to other formats

## Compatibility

The repository has no tags yet. This document describes the current working tree only and makes no compatibility claim between arbitrary commits. Compatibility guarantees will be stated between releases. All Go packages are under `internal/`, so there is no public Go API to keep stable.

## License

MIT, see [LICENSE](LICENSE)
