package main

import (
	"io/fs"
	"os"
	"strings"
)

func mustSub(f fs.FS, dir string) fs.FS {
	s, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return s
}

// japanese reports whether the user's locale looks Japanese.
func japanese() bool {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return strings.HasPrefix(strings.ToLower(v), "ja")
		}
	}
	return systemLocaleJapanese()
}

func tr(en, ja string) string {
	if japanese() {
		return ja
	}
	return en
}
