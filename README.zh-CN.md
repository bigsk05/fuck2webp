# fuck2webp

[English](README.md)

批量图片转换工具，把常见栅格图片转换为 WebP。

## 功能特性

- 输入格式：`.png`、`.jpg`、`.jpeg`、`.bmp`、`.tif`、`.tiff`（扩展名大小写不敏感）
- 输出格式：VP8 有损 WebP 或 VP8L 无损 WebP
- 有损质量可通过 `-q / --quality` 设置，范围 0 到 100（默认 80）
- 一次运行可处理多个文件和目录，并支持设置并发数
- 目录默认只处理当前层，使用 `-r / --recursive` 可包含子目录
- 自动应用 JPEG 与 TIFF 输入的 EXIF 方向信息
- 输出名冲突时自动区分，并通过临时文件写入
- 默认跳过已存在的输出文件，除非设置 `--overwrite`

## 环境要求

- Go 1.27.4 或更高版本，以 `go.mod` 声明为准
- 无需 cgo 或外部 C 编译器；所有依赖均为纯 Go，可干净地交叉编译

## 构建

在仓库根目录执行：

```bash
go vet ./...
go test ./...
go build -o fuck2webp .
```

二进制文件生成在 `./fuck2webp`。

### 交叉编译

无需 C 工具链，设置 `CGO_ENABLED=0` 后即可构建任意 Go 目标平台：

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o fuck2webp-linux-amd64 .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o fuck2webp-windows-amd64.exe .
```

## 用法

选项可以写在输入路径之前或之后。

```bash
fuck2webp [flags] <file-or-dir>...
```

### 参数

| 参数 | 说明 |
| --- | --- |
| `-h, --help` | 显示帮助 |
| `-o, --out string` | 输出目录或输出文件 |
| `-q, --quality float` | 有损质量，范围 0 到 100（默认 80） |
| `--lossless` | 使用无损编码 |
| `-r, --recursive` | 包含子目录 |
| `--overwrite` | 覆盖已存在的输出文件 |
| `-j, --workers int` | 并发转换数（默认为 CPU 核心数） |
| `-v, --verbose` | 输出每个文件的转换日志 |

设置 `--lossless` 时，`--quality` 不生效。

### 示例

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

### 输出命名

| 输入 | 命令 | 输出 |
| --- | --- | --- |
| `photo.png` | `fuck2webp photo.png` | `photo.webp` |
| `photo.png` | `fuck2webp -o art.webp photo.png` | `art.webp` |
| `photo.png` | `fuck2webp -o out photo.png` | `out/photo.webp` |
| `a.png`, `b.jpg` | `fuck2webp -o out a.png b.jpg` | `out/a/a.webp`, `out/b/b.webp` |
| `a.png`, `a.jpg` | `fuck2webp -o out a.png a.jpg` | `out/a/a.png.webp`, `out/a/a.jpg.webp` |
| `photos/` | `fuck2webp -o out photos/` | `out/<相对路径>.webp` |

当有多个输入且指定了输出目录时，每个输入会放入以其主文件名命名的子目录。如果两个输出会重名，则会在文件名中加入原始扩展名以作区分。隐藏文件和隐藏目录始终会被跳过。

### 退出码

| 退出码 | 含义 |
| --- | --- |
| `0` | 全部任务成功 |
| `1` | 转换失败或运行时错误 |
| `2` | 参数错误，并打印用法 |

部分文件转换失败时同样返回 `1`。汇总行格式为 `converted: success N, failed N, skipped N`。

## 开发说明

错误由 `internal/apperr` 中的哨兵错误表示；包装器会附加结构化上下文与资源标识，并支持 `errors.Is` / `errors.As`。CLI 只在一处报告错误，由 `main.go` 映射到退出码。

```text
main.go             Cobra 命令、参数校验与退出码映射
internal/cli        任务收集、并发转换、原子写入与结果报告
internal/convert    解码、EXIF 方向修正与 WebP 编码
internal/apperr     哨兵错误与结构化包装器
```

## 已知限制

- Go 的 JPEG 解码器不支持 CMYK 输入
- 多页 TIFF 只处理第一页
- EXIF 方向信息仅应用于 JPEG 与 TIFF 输入
- 输出固定为 WebP，不支持反向转换回其他格式

## 兼容性

仓库目前没有 tag。本文档只描述当前工作树，不宣称任意提交之间兼容。兼容性承诺仅在版本与版本之间给出。所有 Go 包都位于 `internal/`，因此没有需要保持稳定的公开 Go API。

## 许可证

MIT，详见 [LICENSE](LICENSE)
