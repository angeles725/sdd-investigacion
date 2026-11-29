package cdphysical

import "strings"

// splitMode selects what the splitter cuts at: stmtMode only at a top-level `;`, segMode at `;` `&&` `||` and `|`
// in every code level, each nested `$( )` body being a command of its own.
type splitMode int

const (
	stmtMode splitMode = iota
	segMode
)

// Placeholders a nested body leaves in the text of the command that encloses it (segMode); they are part of the
// observable text, so the bytes are the script's.
const (
	maskSubst = "$(…)"
	maskParen = "(…)"
	maskBack  = "`…`"
)

// split is the result of cutting one text: masked commands, the same commands with nested bodies kept verbatim
// (parallel slices), and whether the quote/substitution context did not balance.
type split struct {
	parts, raw []string
	open       bool
}

// opener opens a nested code level in segMode and is plain text in stmtMode.
func (p *splitter) opener(mask, raw string) {
	if p.mode == segMode {
		p.openLevel(mask, raw)
	} else {
		p.put(raw)
	}
}

func (p *splitter) closer(raw string) {
	if p.mode == segMode {
		p.closeLevel(raw)
	} else {
		p.put(raw)
	}
}

// splitCommands cuts s. A `#` at a word start in top-level code begins a comment and the rest of s is dropped. A
// context still open at the end, or a `)` that closes nothing, sets split.open (typed unclassifiable by the caller).
func splitCommands(mode splitMode, s string) split {
	p := &splitter{mode: mode, m: [][]byte{nil}, u: [][]byte{nil}, prev: ' '}
	for i := 0; i < len(s); {
		var nx, top byte
		if i+1 < len(s) {
			nx = s[i+1]
		}
		if n := len(p.stack); n > 0 {
			top = p.stack[n-1]
		}
		n, stop := p.step(s[i], nx, top, i+1 < len(s))
		if stop {
			break
		}
		i += n
	}
	if len(p.stack) > 0 {
		p.out.open = true
	}
	for len(p.m) > 0 { // flush every still-open level, innermost first
		p.emit()
		p.m, p.u = p.m[:len(p.m)-1], p.u[:len(p.u)-1]
	}
	return p.out
}

// step consumes the character c (nx follows it, hasNx says it exists, top is the innermost context) and returns how
// many bytes it used; stop is a comment: the rest of the text is dropped. The order of the rules is the script's.
func (p *splitter) step(c, nx, top byte, hasNx bool) (n int, stop bool) {
	if top == 's' {
		p.put(byteStr(c))
		if c == '\'' {
			p.pop()
		}
		return p.advance(c), false
	}
	if c == '\\' {
		t := byteStr(c)
		if hasNx {
			t += byteStr(nx)
		}
		p.put(t)
		p.prev = nx
		return 2, false
	}
	if c == '"' {
		if top == 'd' {
			p.pop()
		} else {
			p.push('d')
		}
		p.put(`"`)
		return p.advance(c), false
	}
	if c == '\'' && top != 'd' {
		p.push('s')
		p.put("'")
		return p.advance(c), false
	}
	if c == '$' && nx == '(' {
		p.push('p')
		p.opener(maskSubst, "$(")
		p.prev = '('
		return 2, false
	}
	if c == '$' && nx == '{' {
		p.push('c')
		p.put("${")
		p.prev = '{'
		return 2, false
	}
	if c == '`' {
		if top == 'b' {
			p.pop()
			p.closer("`")
		} else {
			p.push('b')
			p.opener(maskBack, "`")
		}
		return p.advance(c), false
	}
	if top == 'd' {
		p.put(byteStr(c))
		return p.advance(c), false
	}
	return p.code(c, nx, top)
}

func (p *splitter) advance(c byte) int {
	p.prev = c
	return 1
}

// code is a character in CODE context (the stack is empty, or its top is p, b or c).
func (p *splitter) code(c, nx, top byte) (n int, stop bool) {
	if c == '(' {
		p.push('p')
		p.opener(maskParen, "(")
		return p.advance(c), false
	}
	if c == ')' && top == 'p' {
		p.pop()
		p.closer(")")
		return p.advance(c), false
	}
	if c == '}' && top == 'c' {
		p.pop()
		p.put("}")
		return p.advance(c), false
	}
	if c == '#' && len(p.stack) == 0 && strings.IndexByte(" \t\n\v\f\r;", p.prev) >= 0 {
		return 0, true
	}
	if top != 'c' {
		if n := p.separator(c, nx); n > 0 {
			return n, false
		}
	}
	// A `)` that closes nothing (case-arm pattern, `$(case … a) …;; esac)`) cannot be trusted to the stack:
	// typed unclassifiable, never a silent pass.
	if c == ')' {
		p.out.open = true
	}
	p.put(byteStr(c))
	return p.advance(c), false
}
