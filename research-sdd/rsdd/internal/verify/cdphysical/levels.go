package cdphysical

// splitter is the character scan of the script's _cdp_split. The context stack holds s = '...', d = "...",
// c = ${...}, p = $(...) or (...) and b = a backtick pair; every nested code level has a pair of buffers (masked,
// unmasked). Bytes are scanned, not characters: every delimiter is ASCII, so the cuts are the same.
type splitter struct {
	mode  splitMode
	m, u  [][]byte
	stack []byte
	prev  byte
	out   split
}

func (p *splitter) put(m string) { p.putRaw(m, m) }

func (p *splitter) putRaw(m, r string) {
	l := len(p.m) - 1
	p.m[l] = append(p.m[l], m...)
	for k := 0; k <= l; k++ {
		p.u[k] = append(p.u[k], r...)
	}
}

func (p *splitter) emit() {
	l := len(p.m) - 1
	p.out.parts = append(p.out.parts, string(p.m[l]))
	p.out.raw = append(p.out.raw, string(p.u[l]))
}

// sep ends the command of the current level and keeps the separator text in the enclosing levels' raw buffers.
func (p *splitter) sep(t string) {
	p.emit()
	l := len(p.m) - 1
	p.m[l], p.u[l] = p.m[l][:0], p.u[l][:0]
	for k := 0; k < l; k++ {
		p.u[k] = append(p.u[k], t...)
	}
}

func (p *splitter) openLevel(mask, raw string) {
	p.putRaw(mask, raw)
	p.m, p.u = append(p.m, nil), append(p.u, nil)
}

func (p *splitter) closeLevel(raw string) {
	p.emit()
	l := len(p.m) - 1
	p.m, p.u = p.m[:l], p.u[:l]
	for k := 0; k < l; k++ {
		p.u[k] = append(p.u[k], raw...)
	}
}

func (p *splitter) push(c byte) { p.stack = append(p.stack, c) }
func (p *splitter) pop()        { p.stack = p.stack[:len(p.stack)-1] }

// separator cuts the text at c when it is a separator of the mode and returns the bytes it used (0: not one). In
// stmtMode only a `;` at the top level is; in segMode `;`, `&&`, `||` and `|` are, in every code level.
func (p *splitter) separator(c, nx byte) int {
	if p.mode == stmtMode {
		if c == ';' && len(p.stack) == 0 {
			p.sep(";")
			return p.advance(c)
		}
		return 0
	}
	if c == ';' {
		p.sep(";")
		return p.advance(c)
	}
	if c == '&' && nx == '&' {
		p.sep("&&")
		p.prev = '&'
		return 2
	}
	if c == '|' && nx == '|' {
		p.sep("||")
		p.prev = '|'
		return 2
	}
	if c == '|' {
		p.sep("|")
		return p.advance(c)
	}
	return 0
}

// byteStr is the one-byte string of c (string(c) would encode the byte as a rune).
func byteStr(c byte) string { return string([]byte{c}) }
