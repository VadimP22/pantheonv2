package lib

import "strings"

const (
	apiRoot   = "/api"
	apiPrefix = "/api/"
)

func IsAPIPath(p string) bool {
	return p == apiRoot || strings.HasPrefix(p, apiPrefix)
}
