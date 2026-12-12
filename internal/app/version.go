package app

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var releaseRe = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// major returns the major version of a release version such as v1.2.3.
// Development builds (dev, pseudo-versions, +dirty) have no major.
func major(v string) (int, bool) {
	m := releaseRe.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

// recordedVersions reads the tfdoc versions recorded in the repository:
// .tfdoc/config.yaml and every facts file.
func recordedVersions(root string) []string {
	files := []string{filepath.Join(root, filepath.FromSlash(ConfigPath))}
	more, _ := filepath.Glob(filepath.Join(root, "docs", "services", "*", "*.facts.yaml"))
	files = append(files, more...)
	var out []string
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		for i := 0; i < 10 && sc.Scan(); i++ {
			if v, ok := strings.CutPrefix(sc.Text(), "tfdoc_version:"); ok {
				out = append(out, strings.Trim(strings.TrimSpace(v), `"'`))
				break
			}
		}
		fh.Close()
	}
	return out
}

// VersionWarning returns a warning when the repository was last written by
// a newer major version of tfdoc than current, or "" otherwise.
func VersionWarning(root, current string) string {
	cur, ok := major(current)
	if !ok {
		return ""
	}
	newest, newestV := -1, ""
	for _, v := range recordedVersions(root) {
		if m, ok := major(v); ok && m > newest {
			newest, newestV = m, v
		}
	}
	if newest > cur {
		return "this repository was last written by tfdoc " + newestV + ", a newer major version than " + current + "; upgrade tfdoc before changing it"
	}
	return ""
}
