package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Place is where My Documents is kept, and how the page names it.
type Place struct {
	Dir       string // the folder on disk
	Location  string // shown by the page, e.g. "Documents/My Documents"
	Temporary bool   // lab mode with nowhere kept: the home, and so My Documents, is cleared on every restart
}

const (
	homeLocation   = "Documents/My Documents"
	myWorkLocation = "My work/My Documents"
)

// readLabConf reads lab/'s /var/lib/khoj-lab/lab.conf (docs/contracts.md, "Lab mode, notices and recovery") as
// khoj-lab does: KEY=value lines, the last one wins, quotes and spaces dropped. A missing or unreadable file is
// lab mode off. MY_WORK is off, usb or hub; anything else is usb, khoj-lab's default.
func readLabConf(path string) (labMode bool, myWork string) {
	myWork = "usb"
	f, err := os.Open(path)
	if err != nil {
		return false, myWork
	}
	defer f.Close()
	vals := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		vals[strings.TrimSpace(k)] = strings.Map(func(r rune) rune {
			if r == '"' || r == '\'' || r == ' ' || r == '\t' || r == '\r' {
				return -1
			}
			return r
		}, v)
	}
	switch vals["LAB_MODE"] {
	case "on", "1", "true", "yes":
		labMode = true
	}
	switch vals["MY_WORK"] {
	case "off", "hub":
		myWork = vals["MY_WORK"]
	}
	return labMode, myWork
}

// choosePlace picks My Documents' folder. Outside lab mode it is docs (~/Documents/My Documents). In lab mode the
// student's home is replaced on every start, so it is "My Documents" inside the My work folder (myWork,
// /var/home/student/My work), which khoj-lab keeps across restarts. When My work is off, or its folder is not
// there, documents stay in docs and the page is told they are temporary.
func choosePlace(docs, labConf, myWork string) Place {
	lab, mode := readLabConf(labConf)
	if !lab {
		return Place{Dir: docs, Location: homeLocation}
	}
	if mode != "off" && myWork != "" {
		if fi, err := os.Stat(myWork); err == nil && fi.IsDir() {
			return Place{Dir: filepath.Join(myWork, "My Documents"), Location: myWorkLocation}
		}
	}
	return Place{Dir: docs, Location: homeLocation, Temporary: true}
}
