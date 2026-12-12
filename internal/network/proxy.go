package network

import (
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func environmentProxy(req *http.Request) (*url.URL, error) {
	// Go may silently discard a malformed proxy. Check the same first
	// nonempty setting before letting Go apply its cached NO_PROXY rules.
	raw := os.Getenv("HTTPS_PROXY")
	if raw == "" {
		raw = os.Getenv("https_proxy")
	}
	if raw != "" && !validProxy(raw) {
		return nil, errors.New("invalid proxy")
	}
	return http.ProxyFromEnvironment(req)
}

func validProxy(raw string) bool {
	// Check delimiters before parsing, including empty queries and fragments.
	if strings.ContainsAny(raw, "?#") || strings.Count(raw, "@") > 1 {
		return false
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || u.RawPath != "" || (u.Path != "" && u.Path != "/") {
		return false
	}
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return false
	}
	if u.User != nil {
		user := u.User.Username()
		password, _ := u.User.Password()
		if user == "" || strings.Contains(user, ":") || !validCredential(user) || !validCredential(password) {
			return false
		}
	}
	if strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return false
		}
	}
	host := u.Hostname()
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Is6() == strings.HasPrefix(u.Host, "[") && strings.Trim(ip.Zone(), hostChars+"_.") == ""
	}
	return !strings.HasPrefix(u.Host, "[") && validProxyName(host)
}

func validCredential(value string) bool {
	return utf8.ValidString(value) && strings.IndexFunc(value, unicode.IsControl) < 0
}

const hostChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-"

func validProxyName(host string) bool {
	host = strings.TrimSuffix(host, ".")
	if len(host) > 253 {
		return false
	}
	// Numeric addresses must have passed ParseAddr. Exclude ambiguous
	// shortened, octal and hexadecimal IPv4 spellings.
	numeric := true
	for label := range strings.SplitSeq(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		if strings.Trim(label, hostChars) != "" {
			return false
		}
		if strings.HasPrefix(label, "0x") || strings.HasPrefix(label, "0X") {
			numeric = numeric && strings.Trim(label[2:], "0123456789abcdefABCDEF") == ""
		} else {
			numeric = numeric && strings.Trim(label, "0123456789") == ""
		}
	}
	return !numeric
}
