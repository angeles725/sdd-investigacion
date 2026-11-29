package sources

import (
	"fmt"
	"io"
)

// scan is one run over one corpus.
type scan struct {
	w         io.Writer
	target    string
	corpus    string
	src       registry
	mds       *mdSet
	rc        int
	blockText map[string][]byte // block files LEVEL 4 has read (nil data: unreadable)
}

func (v *scan) say(format string, a ...any) { fmt.Fprintf(v.w, format+"\n", a...) }
