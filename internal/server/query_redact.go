package server

import (
	"fmt"
	"regexp"
	"strings"
)

// GXB (gxb-2): the request log's query field holds the parameter NAMES only. Every value is replaced by its length
// ("q=[redacted 23 chars]"), so search words, OAuth codes and state never reach a log. A name that is not a plain
// short identifier is redacted too ("[key redacted 40 chars]"). At most queryRedactMaxPairs pairs are written, then
// "[+N more]". The raw query string is split on '&' only; nothing is decoded, so an encoded '=' or '&' inside a value
// stays inside that value and is never logged.

const queryRedactMaxPairs = 16

var queryRedactKeyRE = regexp.MustCompile(`\A[A-Za-z0-9_.\-\[\]]{1,32}\z`)

func redactQuery(raw string) string {
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, "&")
	out := make([]string, 0, len(parts))
	seen := 0
	for _, p := range parts {
		if p == "" {
			continue
		}
		seen++
		if seen > queryRedactMaxPairs {
			continue
		}
		key, value, hasValue := strings.Cut(p, "=")
		name := key
		if !queryRedactKeyRE.MatchString(key) {
			name = fmt.Sprintf("[key redacted %d chars]", len(key))
		}
		if hasValue {
			out = append(out, fmt.Sprintf("%s=[redacted %d chars]", name, len(value)))
		} else {
			out = append(out, name)
		}
	}
	if seen > queryRedactMaxPairs {
		out = append(out, fmt.Sprintf("[+%d more]", seen-queryRedactMaxPairs))
	}
	return strings.Join(out, "&")
}
