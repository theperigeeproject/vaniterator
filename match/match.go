package match

import (
	"os"
	"strings"
)

// Charset is the bech32 character set.
const Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

// ParseArglist splits a comma-delimited phrase list.
func ParseArglist(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// LoadFile reads one phrase per line.
func LoadFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

// Sanitize trims whitespace, lowercases and dedupes, preserving order.
func Sanitize(raw []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// Validate returns every phrase containing a character outside the bech32 charset.
func Validate(phrases []string) []string {
	var bad []string
	for _, p := range phrases {
		if !valid(p) {
			bad = append(bad, p)
		}
	}
	return bad
}

func valid(p string) bool {
	for _, r := range p {
		if !strings.ContainsRune(Charset, r) {
			return false
		}
	}
	return true
}

// MatchesSequence reports whether addr contains n phrases concatenated
// directly one after another, each phrase drawn from phrases with
// repetition allowed. n==1 reduces to "contains any phrase".
func MatchesSequence(addr string, phrases []string, n int) bool {
	if n <= 0 {
		return true
	}
	memo := make(map[[2]int]bool)
	var at func(pos, remaining int) bool
	at = func(pos, remaining int) bool {
		if remaining == 0 {
			return true
		}
		key := [2]int{pos, remaining}
		if v, ok := memo[key]; ok {
			return v
		}
		res := false
		for _, p := range phrases {
			if strings.HasPrefix(addr[pos:], p) {
				if at(pos+len(p), remaining-1) {
					res = true
					break
				}
			}
		}
		memo[key] = res
		return res
	}
	for i := 0; i <= len(addr); i++ {
		if at(i, n) {
			return true
		}
	}
	return false
}
