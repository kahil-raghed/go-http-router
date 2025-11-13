package httprouter

import "strings"

func preparePath(path string) string {
	return "/" + strings.Trim(path, "/")
}
