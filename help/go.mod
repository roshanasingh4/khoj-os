module github.com/roshanasingh4/khoj-os/help

go 1.27.0

require github.com/roshanasingh4/khoj-os/docs/guides v0.0.0

// The user guides (docs/guides) are one source for the dashboard's /help and this OS Help app.
replace github.com/roshanasingh4/khoj-os/docs/guides => ../docs/guides
