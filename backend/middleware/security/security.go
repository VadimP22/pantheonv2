package security

import (
	"errors"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"

	"backend/lib"
)

const (
	headerContentTypeOptions    = "X-Content-Type-Options"
	headerFrameOptions          = "X-Frame-Options"
	headerContentSecurityPolicy = "Content-Security-Policy"
	headerReferrerPolicy        = "Referrer-Policy"
	headerCacheControl          = "Cache-Control"
	headerContentType           = "Content-Type"
	contentTypeJSON             = "application/json"
)

var (
	errInvalidOrigin        = errors.New("недопустимый источник запроса")
	errUnsupportedMediaType = errors.New("требуется Content-Type application/json")
)

func New(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set(headerContentTypeOptions, "nosniff")
		header.Set(headerFrameOptions, "DENY")
		header.Set(headerContentSecurityPolicy, "frame-ancestors 'none'")
		header.Set(headerReferrerPolicy, "no-referrer")

		apiPath := lib.IsAPIPath(r.URL.Path)
		if apiPath {
			header.Set(headerCacheControl, "no-store")
		}

		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		if !apiPath {
			next.ServeHTTP(w, r)
			return
		}
		if !isUnsafeMethod(r.Method) {
			next.ServeHTTP(w, r)
			return
		}

		if !validOriginOrFetchSite(r) {
			lib.WriteError(w, http.StatusForbidden, errInvalidOrigin)
			return
		}
		if !validContentType(r) {
			lib.WriteError(w, http.StatusUnsupportedMediaType, errUnsupportedMediaType)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func validOriginOrFetchSite(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return validFetchSite(r)
	}
	if len(origins) != 1 {
		return false
	}
	return validOrigin(r, origins[0])
}

func validOrigin(r *http.Request, raw string) bool {
	value := strings.TrimSpace(raw)
	if value == "" || strings.EqualFold(value, "null") || strings.ContainsAny(value, "?#") {
		return false
	}
	u, err := url.Parse(value)
	if err != nil {
		return false
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
		return false
	}
	if u.Opaque != "" || u.Host == "" || u.Hostname() == "" || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.HasSuffix(u.Host, ":") {
		return false
	}

	originPort := u.Port()
	if originPort != "" && !isValidPort(originPort) {
		return false
	}
	defaultPort := "80"
	if strings.EqualFold(u.Scheme, "https") {
		defaultPort = "443"
	}
	if originPort == "" {
		originPort = defaultPort
	}

	requestHost, requestPort, ok := parseRequestHost(r.Host)
	if !ok || !strings.EqualFold(u.Hostname(), requestHost) {
		return false
	}
	if requestPort != "" {
		return requestPort == originPort
	}
	return originPort == defaultPort
}

func validFetchSite(r *http.Request) bool {
	values := r.Header.Values("Sec-Fetch-Site")
	if len(values) == 0 {
		return true
	}
	if len(values) != 1 {
		return false
	}
	value := strings.TrimSpace(values[0])
	return strings.EqualFold(value, "same-origin") || strings.EqualFold(value, "none")
}

func validContentType(r *http.Request) bool {
	if r.ContentLength == 0 && len(r.TransferEncoding) == 0 {
		return true
	}
	values := r.Header.Values(headerContentType)
	if len(values) != 1 {
		return false
	}
	raw := strings.TrimSpace(values[0])
	if raw == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return false
	}
	return strings.EqualFold(mediaType, contentTypeJSON)
}

func parseRequestHost(hostHeader string) (string, string, bool) {
	if hostHeader == "" {
		return "", "", false
	}
	if host, port, err := net.SplitHostPort(hostHeader); err == nil {
		if host == "" || port == "" || !isValidPort(port) {
			return "", "", false
		}
		return host, port, true
	}
	if !strings.Contains(hostHeader, ":") {
		return hostHeader, "", true
	}
	if strings.HasPrefix(hostHeader, "[") && strings.HasSuffix(hostHeader, "]") {
		host := strings.TrimSuffix(strings.TrimPrefix(hostHeader, "["), "]")
		if host != "" {
			return host, "", true
		}
	}
	return "", "", false
}

func isValidPort(port string) bool {
	if port == "" {
		return false
	}
	value := 0
	for i := 0; i < len(port); i++ {
		c := port[i]
		if c < '0' || c > '9' {
			return false
		}
		value = value*10 + int(c-'0')
		if value > 65535 {
			return false
		}
	}
	return value >= 1
}
