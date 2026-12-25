package tutor

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// avx2Flags are the CPU features the AVX2 llama-server build is compiled with
// (GGML_AVX, GGML_AVX2, GGML_FMA, GGML_F16C, GGML_BMI2). All must be present.
var avx2Flags = []string{"avx", "avx2", "fma", "f16c", "bmi2"}

// ReadCPUFlags returns the feature flags of the first CPU in a /proc/cpuinfo file.
func ReadCPUFlags(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "flags") {
			continue
		}
		i := strings.IndexByte(line, ':')
		if i < 0 {
			continue
		}
		flags := map[string]bool{}
		for _, fl := range strings.Fields(line[i+1:]) {
			flags[fl] = true
		}
		return flags, nil
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return map[string]bool{}, nil
}

// SupportsAVX2 reports whether the AVX2 build can run with these CPU flags.
func SupportsAVX2(flags map[string]bool) bool {
	for _, f := range avx2Flags {
		if !flags[f] {
			return false
		}
	}
	return true
}

// PickBuild returns "avx2" or "baseline". pref is "auto", "avx2" or "baseline";
// "auto" reads the CPU flags and falls back to "baseline" if they cannot be read.
func PickBuild(pref, cpuinfoPath string) (string, error) {
	switch pref {
	case "avx2", "baseline":
		return pref, nil
	case "", "auto":
		flags, err := ReadCPUFlags(cpuinfoPath)
		if err != nil || !SupportsAVX2(flags) {
			return "baseline", nil
		}
		return "avx2", nil
	}
	return "", fmt.Errorf("unknown build %q (want auto, avx2 or baseline)", pref)
}

// ReadMemInfo returns MemTotal and MemAvailable from /proc/meminfo, in MiB.
func ReadMemInfo(path string) (totalMiB, availMiB int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		kb, perr := strconv.ParseInt(fields[1], 10, 64)
		if perr != nil {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			totalMiB = kb / 1024
		case "MemAvailable:":
			availMiB = kb / 1024
		}
	}
	if err := sc.Err(); err != nil {
		return 0, 0, err
	}
	if totalMiB == 0 {
		return 0, 0, fmt.Errorf("%s: no MemTotal", path)
	}
	return totalMiB, availMiB, nil
}
