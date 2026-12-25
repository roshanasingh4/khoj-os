module github.com/roshanasingh4/khoj-os/dashboard

go 1.27.0

toolchain go1.27.5

require (
	github.com/roshanasingh4/khoj-os/docs/guides v0.0.0
	github.com/roshanasingh4/khoj-os/i18n v0.0.0
	github.com/roshanasingh4/khoj-os/requests v0.0.0
	golang.org/x/crypto v0.62.0
	modernc.org/sqlite v1.64.0
)

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.51.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

// The user guides (docs/guides) are one source for the dashboard's /help and the OS Help app.
replace github.com/roshanasingh4/khoj-os/docs/guides => ../docs/guides

// The message catalogs' loader and ICU formatter (docs/i18n.md), shared with the OS.
replace github.com/roshanasingh4/khoj-os/i18n => ../i18n

// The children's requests (requests/): one package for this dashboard and the school's.
replace github.com/roshanasingh4/khoj-os/requests => ../requests
