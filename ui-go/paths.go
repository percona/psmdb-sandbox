package main

import "strings"

// safeFileName reports whether name stays a single file in its directory, also when used as a glob prefix.
func safeFileName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\*?[\x00")
}
