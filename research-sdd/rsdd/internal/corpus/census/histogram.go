package census

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// The histogram is the awk program of the script: one record per line of the `find -printf '%s %p\n'` stream,
// the extension of the last path component, a count and a byte sum per extension. The records are the LINES of
// that stream, so a file name holding a newline is several records (the pieces after the first are read as if they
// were `<size> <path>` lines). That is kept on purpose, byte for byte; see the package doc.

const noExt = "(no ext)"

type tally struct {
	count int
	bytes float64
}

type histogram struct {
	l     loc
	types map[string]*tally
}

func newHistogram(l loc) *histogram { return &histogram{l: l, types: map[string]*tally{}} }

func (h *histogram) add(ext string, size float64) {
	t := h.types[ext]
	if t == nil {
		t = &tally{}
		h.types[ext] = t
	}
	t.count++
	t.bytes += size
}

// file is one regular file found by the walk.
func (h *histogram) file(size int64, path string) {
	if !strings.Contains(path, "\n") {
		h.add(h.extOf(path), float64(size))
		return
	}
	for _, rec := range strings.Split(strconv.FormatInt(size, 10)+" "+path, "\n") {
		h.record(rec)
	}
}

// record is one line of the stream: $1 is its size, the path is what follows the first field and one character.
func (h *histogram) record(line string) {
	rs := h.l.runes(line)
	i := 0
	for i < len(rs) && (rs[i] == ' ' || rs[i] == '\t') {
		i++
	}
	j := i
	for j < len(rs) && rs[j] != ' ' && rs[j] != '\t' {
		j++
	}
	// substr($0, length($1) + 2): the path starts one character after the first field, counted from the record's start.
	path := h.l.text(rs[min(j-i+1, len(rs)):])
	h.add(h.extOf(path), awkNum(h.l.text(rs[i:j])))
}

// extOf is the extension rule: the text after the last dot of the last path component, folded to lower case, unless
// the dot is the first character (a dotfile) or ends the name.
func (h *histogram) extOf(path string) string {
	base := path[strings.LastIndexByte(path, '/')+1:]
	// The dot is one byte in every encoding, so it is found on bytes; a dot in the first column is a dotfile.
	dot := strings.LastIndexByte(base, '.')
	if dot < 1 || dot == len(base)-1 {
		return noExt
	}
	ext := base[dot+1:]
	if isASCII(ext) { // the common case: no decoding, and nothing allocated for a name that is already lower case
		return strings.ToLower(ext)
	}
	for _, r := range h.l.runes(ext) {
		if isInvalid(r) {
			return noExt // awk's [^.] does not match a byte that is not a character, so the pattern fails
		}
	}
	return h.l.lower(ext)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// row is one printed line of the report.
type row struct {
	ext     string
	count   int
	text    string // what sort sees: the printf line without its sort key
	starred bool
}

const mib = 1048576.0

// rows formats and orders the histogram. A type is starred at countMin files or mbBytes bytes. Rows are ordered by
// count, largest first, and rows of the same count by their whole text in reverse byte order (`sort -rn`).
func (h *histogram) rows(countMin float64, mbBytes float64) []row {
	rows := make([]row, 0, len(h.types))
	for ext, t := range h.types {
		star := float64(t.count) >= countMin || t.bytes >= mbBytes
		flag := ""
		if star {
			flag = "*"
		}
		pad := strings.Repeat(" ", max(0, 16-h.l.width(ext)))
		rows = append(rows, row{ext: ext, count: t.count, starred: star,
			text: fmt.Sprintf("%s%s  %8d  %s  %s", ext, pad, t.count, megabytes(t.bytes/mib), flag)})
	}
	slices.SortFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(b.count, a.count), strings.Compare(b.text, a.text))
	})
	return rows
}

// megabytes is printf "%10.1f". The sum is a double: a record that is not a size can make it infinite or not a
// number, which gawk prints with its sign and WITHOUT the field width: +inf, -inf, +nan or -nan.
func megabytes(v float64) string {
	switch {
	case math.IsNaN(v):
		if math.Signbit(v) {
			return "-nan"
		}
		return "+nan"
	case math.IsInf(v, 1):
		return "+inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	return fmt.Sprintf("%10.1f", v)
}
