package census

import "strings"

// The two forms that CLAIM a type by a bare name or a list (kit #1986): a backtick span whose whole content is a
// type token or a list of them, and the head of a bullet of '## Dismissed file types'. Both read a leading list
// with parseList, the port of the script's _parse_list.

func (li list) valid() bool {
	for _, it := range li.items {
		if it == bad {
			return false
		}
	}
	return true
}

func (li list) slashed() bool {
	for _, s := range li.seps {
		if s == "/" {
			return true
		}
	}
	return false
}

func dotted(it string) bool { return strings.HasPrefix(it, ".") }

// claimedType is the type a dotted token claims: its last segment ('.tar.gz' claims 'gz'); a bare token claims itself.
func claimedType(it string) string {
	t := strings.TrimPrefix(it, ".")
	if dotted(it) {
		return t[strings.LastIndexByte(t, '.')+1:]
	}
	return it
}

// spanClaims reads the backtick spans of the claim text, paired per line, and returns the types they claim.
func (l loc) spanClaims(claims []string) []string {
	var out []string
	for _, line := range claims {
		for {
			a := strings.IndexByte(line, '`')
			if a < 0 {
				break
			}
			b := strings.IndexByte(line[a+1:], '`')
			if b < 0 {
				break
			}
			span := line[a+1 : a+1+b]
			line = line[a+1+b+1:]
			if span != "" {
				out = append(out, l.spanTypes(span)...)
			}
		}
	}
	return out
}

// spanTypes: the whole content must be a clean list. A '/'-joined list needs every item dotted (else it is a path),
// and a multi-item list refuses wholly when a bare item is under three characters ('R&D', 'x, y').
func (l loc) spanTypes(span string) []string {
	li := l.parseList(span)
	if li.rest != "" || len(li.items) == 0 || !li.valid() {
		return nil
	}
	for _, it := range li.items {
		if li.slashed() && !dotted(it) {
			return nil
		}
		if len(li.items) > 1 && !dotted(it) && l.width(it) < 3 {
			return nil
		}
	}
	out := make([]string, len(li.items))
	for i, it := range li.items {
		out[i] = claimedType(it)
	}
	return out
}

// headClaims reads the bullets of the Dismissed section: a dotted head token claims its last segment; a bare one
// claims only in list shape (another item follows it, or the list ends the line) and with three characters or more.
func (l loc) headClaims(dismissed []string) []string {
	var out []string
	for _, line := range dismissed {
		head, ok := l.bulletText(line)
		if !ok || head == "" {
			continue
		}
		li := l.parseList(head)
		if !li.valid() {
			continue
		}
		if li.slashed() && l.pathLike(li) {
			continue
		}
		for i, it := range li.items {
			switch {
			case dotted(it):
				out = append(out, claimedType(it))
			case l.width(it) >= 3 && (i < len(li.items)-1 || li.term):
				out = append(out, it)
			}
		}
	}
	return out
}

// pathLike: a '/' head list holding a bare item of four characters or more ('vendor/xml') is a path.
func (l loc) pathLike(li list) bool {
	for _, it := range li.items {
		if !dotted(it) && l.width(it) >= 4 {
			return true
		}
	}
	return false
}

// bulletText is sed 's/^[[:space:]]*[-*+][[:space:]]+(.*)$/\1/p': the text after a bullet marker.
func (l loc) bulletText(line string) (string, bool) {
	rs := l.trimSpaceLeft(l.runes(line))
	if len(rs) == 0 || !strings.ContainsRune("-*+", rs[0]) {
		return "", false
	}
	rest := l.trimSpaceLeft(rs[1:])
	if len(rest) == len(rs)-1 {
		return "", false
	}
	return l.text(rest), true
}
