package cli

import (
	"go.gh.ink/toolbox/expr"
	"go.gh.ink/toolbox/xfmt"
)

// encodingLabel describes the active encoding mode
func encodingLabel(lossless bool, quality float32) string {
	return expr.Ternary(lossless, "lossless", xfmt.Sprintf("lossy q=%.0f", quality))
}

// humanSize formats a byte count
func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return xfmt.Sprintf("%dB", n)
	}
	value := float64(n)
	for _, suffix := range []string{"KB", "MB", "GB"} {
		value /= unit
		if value < unit {
			return xfmt.Sprintf("%.1f%s", value, suffix)
		}
	}
	return xfmt.Sprintf("%.1fTB", value/unit)
}
