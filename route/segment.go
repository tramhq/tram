package route

import (
	"strings"
	"unicode/utf8"
)

// ValidSegment checks the decoded value shared by a path helper and its
// controller. HTMLAliases reserves the .html suffix on the final value.
func ValidSegment(value string, htmlAlias bool) bool {
	return value != "" && value != "." && value != ".." &&
		utf8.ValidString(value) && !strings.ContainsAny(value, "/\\\x00") &&
		(!htmlAlias || !strings.HasSuffix(value, ".html"))
}

// ValidLeadingSegment keeps framework addresses out of application links.
func ValidLeadingSegment(value string) bool {
	return value != "_tram" && ValidSegment(value, false)
}
