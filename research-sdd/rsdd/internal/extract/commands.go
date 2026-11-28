// Package extract owns the rsdd commands for extractors. It only composes its sub-packages' command tables; each
// sub-package owns one command (pdf: the page-anchored PDF extractor). See docs/adding-a-command.md.
package extract

import (
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/extract/pdf"
)

// Commands is this domain's contribution to the command table. A unit adds its entries here and never edits
// internal/commands.
var Commands = append([]cli.Command(nil), pdf.Commands...)
