package execfile_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestParallelPackagesWriteExecutablesThroughExecfile pins the rule behind kit issue #2943: in a package whose
// tests call t.Parallel, a test file must not create an executable with os.WriteFile or os.OpenFile (a literal
// mode with an execute bit). The sibling tests fork, a child that inherits the open descriptor makes the exec of
// the file fail with ETXTBSY, so such files are written with execfile.WriteFile / execfile.Write (the fork lock).
func TestParallelPackagesWriteExecutablesThroughExecfile(t *testing.T) {
	root := filepath.Join("..", "..") // research-sdd/rsdd/internal
	fset := token.NewFileSet()
	type pkg struct {
		parallel bool
		sites    []string
	}
	pkgs := map[string]*pkg{}
	walked := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != root && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		walked++
		p := pkgs[filepath.Dir(path)]
		if p == nil {
			p = &pkg{}
			pkgs[filepath.Dir(path)] = p
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if sel.Sel.Name == "Parallel" && len(call.Args) == 0 {
				p.parallel = true
			}
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == "os" && (sel.Sel.Name == "WriteFile" || sel.Sel.Name == "OpenFile") && len(call.Args) == 3 {
				if lit, ok := call.Args[2].(*ast.BasicLit); ok && lit.Kind == token.INT {
					if v, err := strconv.ParseInt(lit.Value, 0, 64); err == nil && v&0o111 != 0 {
						p.sites = append(p.sites, fset.Position(call.Pos()).String()+": os."+sel.Sel.Name+" with mode "+lit.Value)
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if walked < 100 {
		t.Fatalf("walked only %d test files under %s: the guard cannot see the tree", walked, root)
	}
	var bad []string
	for _, p := range pkgs {
		if p.parallel {
			bad = append(bad, p.sites...)
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Errorf("executables written with os.WriteFile/os.OpenFile in packages with parallel tests (use execfile.WriteFile):\n%s", strings.Join(bad, "\n"))
	}
}
