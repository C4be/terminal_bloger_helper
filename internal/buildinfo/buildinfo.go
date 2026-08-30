// Package buildinfo exposes values that can be overridden with -ldflags.
package buildinfo

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info is immutable build metadata used by the CLI.
type Info struct {
	Version string
	Commit  string
	Date    string
}

// Current returns the metadata embedded in the running binary.
func Current() Info {
	return Info{
		Version: Version,
		Commit:  Commit,
		Date:    Date,
	}
}
