module github.com/roshanasingh4/khoj-os/policyd

go 1.24

// The safety blocklist reader is safety/'s own package (docs/contracts.md,
// "Child online safety"), used from this repository's copy.
require github.com/roshanasingh4/khoj-os/safety v0.0.0

replace github.com/roshanasingh4/khoj-os/safety => ../safety
