// Package parity is `rsdd verify parity <deliverable-file> <block-file-or-dir>`, the port of verify-parity.sh: the
// corpus-to-derived-artifact PARITY gate. Every load-bearing value of a shipped deliverable (a hex colour token,
// #RRGGBB or #RGB, case-insensitive) must exist somewhere in the certified block set it derives from; a hex that is in
// the deliverable and in no block is drift (exit 1, each one listed). Exit 0 is parity (or a deliverable with no hex at
// all), 2 is a usage error, a missing file, or a block directory with no canonical block file.
//
// The report is byte-identical to the script's, which stays as the frozen oracle of the differential tests
// (testdata/legacy). The differences, each pinned by a Go test, are listed in tool-registry.d/verify-parity.md.
package parity
