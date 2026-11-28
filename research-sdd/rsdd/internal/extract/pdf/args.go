package pdf

import _ "embed" // helpText and pymupdfSource are embedded files

// helpText is `sed -n '2,40p' extract-pdf.sh`: the script printed its own header lines, so the port prints the
// same bytes. (The range ends past the comment block, so the first lines of code come with it, as they always did.)
//
//go:embed embed/help.txt
var helpText string

// options is the parsed command line.
type options struct {
	out, rng, lang, engine, in string
	premium, force, quiet      bool
}

// defaultLang is the OCR language list of Tier 2.
const defaultLang = "spa+eng"

// parsed is the outcome of the option loop: the options, or a request for help, or the reason it stopped.
type parsed struct {
	o       options
	help    bool
	problem string
}

// parseArgs is the script's `while case` loop, in order: the first thing that ends the run wins, so `-h` before
// an unknown option prints the help and `--bogus` before `-h` is the error. The last positional is the input.
// A value option as the last word has no value: the script died there with bash's "unbound variable" error
// (exit 1); the port says which option lacks its value.
func parseArgs(args []string) parsed {
	p := parsed{o: options{lang: defaultLang}}
	for rest := args; len(rest) > 0; {
		a := rest[0]
		rest = rest[1:]
		switch a {
		case "-o", "-p", "--lang", "--engine":
			if len(rest) == 0 {
				p.problem = "option " + a + " needs a value"
				return p
			}
			p.o.setValue(a, rest[0])
			rest = rest[1:]
		case "--premium":
			p.o.premium = true
		case "-f", "--force":
			p.o.force = true
		case "-q", "--quiet":
			p.o.quiet = true
		case "-h", "--help":
			p.help = true
			return p
		default:
			if len(a) > 0 && a[0] == '-' {
				p.problem = "unknown option: " + a
				return p
			}
			p.o.in = a
		}
	}
	return p
}

func (o *options) setValue(flag, v string) {
	switch flag {
	case "-o":
		o.out = v
	case "-p":
		o.rng = v
	case "--lang":
		o.lang = v
	case "--engine":
		o.engine = v
	}
}
