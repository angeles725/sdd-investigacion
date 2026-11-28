package renderdrawing

import _ "embed"

// rendererSource is the embedded Python renderer, the heredoc body of the legacy script, byte for byte. It is
// the one part of the tool that stays Python: ezdxf and matplotlib have no Go equivalent.
//
//go:embed embed/render.py
var rendererSource []byte
