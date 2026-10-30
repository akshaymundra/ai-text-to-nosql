package utils

import "net/url"

var localHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "::1": true}

// IsLocalURL reports whether raw points at this machine. It guards every place the server would call a URL a
// client chose (SSRF) and the seeder, which drops tables.
func IsLocalURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && localHosts[u.Hostname()]
}
