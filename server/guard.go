// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package server

import (
	"net"
	"net/http"
	"strings"
)

// guard protects the server, which has no login, against two attacks from
// other websites open in the browser:
//
//   - Cross-site requests: another website makes the browser send a command
//     (form post, fetch) to 127.0.0.1. http.CrossOriginProtection rejects
//     unsafe methods whose Sec-Fetch-Site or Origin header is foreign.
//   - DNS rebinding: a foreign host name resolves to 127.0.0.1, which would
//     make the server same-origin for that website. Requests are only
//     accepted for loopback host names.
//
// Requests without these headers (curl, scripts) are not from a browser,
// and are accepted.
func guard(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	return cop.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// isLoopbackHost reports whether the Host header names this computer:
// localhost or a loopback address, with or without port.
func isLoopbackHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport // no port
	}
	host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
