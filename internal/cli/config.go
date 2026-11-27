// Package cli implements the command line conversion workflow
package cli

// Config holds command line options
type Config struct {
	// OutDir is the output directory or output file path
	OutDir string
	// Quality sets lossy quality from 0 to 100
	Quality float64
	// Lossless enables lossless encoding
	Lossless bool
	// Recursive includes subdirectories
	Recursive bool
	// Overwrite permits replacing existing output files
	Overwrite bool
	// Workers sets the number of conversion workers
	Workers int
	// Verbose enables per file logging
	Verbose bool
}
