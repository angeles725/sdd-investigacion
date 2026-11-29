package cdphysical

import "testing"

func TestIsRooted(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{
		`dirname "$0"`: true, `dirname -- "$0"`: true, `dirname "${0}"`: true, `dirname -- "${0}"`: true, "${BASH_SOURCE[0]}": true, `"$_rsdd_s"`: true,
		`dirname $0`: false, `dirname "$1"`: false, `dirname  "$0"`: false, `$_rsdd_s`: false, "BASH_SOURC": false, "": false,
	} {
		if got := isRooted(in); got != want {
			t.Errorf("isRooted(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestRefersTo(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		code, name string
		want       bool
	}{
		{`$K`, "K", true}, {`${K}`, "K", true}, {`"$K/.."`, "K", true}, {`$K`, "KX", false}, {`$KX`, "K", false}, {`$K_`, "K", false}, {`$K1`, "K", false},
		{`${KIT}`, "K", false}, {`K`, "K", false}, {`$ K`, "K", false}, {`a $K`, "K", true}, {`$X $K`, "K", true}, {`$$K`, "K", true}, {`${ K}`, "K", false},
		{`$K-`, "K", true}, {`${K:-x}`, "K", true}, {`$`, "K", false}, {`${`, "K", false}, {`é$K`, "K", true}, {`$Ké`, "K", true},
	} {
		if got := refersTo(c.code, c.name); got != c.want {
			t.Errorf("refersTo(%q, %q) = %v, want %v", c.code, c.name, got, c.want)
		}
	}
}

func TestHasCD(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{
		"cd x": true, "cd\tx": true, "cd\nx": true, "cd\vx": true, "cd\fx": true, "cd\rx": true, "cd/x": false, "cd`": false, "xcd x": true, "cd ": true, `cd"x"`: true, "cd-P": true, "cd-Px": true,
		"cd": false, "cdx": false, "c d": false, "": false, "cd-": false, "CD x": false, "c": false, "cdcd": false, "cdcd ": true,
	} {
		if got := hasCD(in); got != want {
			t.Errorf("hasCD(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestHasCDP(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{
		"cd -P ": true, "cd -P x": true, `cd -P"x"`: true, "cd\t-P\tx": true, "cd   -P x": true, "xcd -P y": true, "cd -P\n": true,
		"cd -P": false, "cd -Px": false, "cd-P x": false, "cd -p x": false, "cd -L x": false, "cd -- x": false, "cd x -P y": false, "": false,
		"cd -P-": false, "cd ": false, "cd   ": false, "cd \t": false, "cd -P\"": true, "cd -P\t": true, "cd -P\v": true, "cd -P\f": true, "cd -P\r": true, "cd\v-P x": true, "cd\f-P x": true, "cd\r-P x": true, "cd  -": false, "cd": false, "cd -": false, "cd -P'": false, "cd P x": false, "cdcd -P x": true,
	} {
		if got := hasCDP(in); got != want {
			t.Errorf("hasCDP(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestIsIdent(t *testing.T) {
	t.Parallel()
	for c := 0; c < 256; c++ {
		want := c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if got := isIdent(byte(c)); got != want {
			t.Errorf("isIdent(%q) = %v, want %v", byte(c), got, want)
		}
	}
}
