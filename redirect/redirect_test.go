package redirect

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestTarget(t *testing.T) {
	tests := []struct{ sub, want string }{
		{"hunger", "https://menu.tum.sexy/"},
		{"kjhdsfjkdfsgkjldsfgkjl", "https://tum.sexy/"},
		{"mgbs", "https://www.moodle.tum.de/course/view.php?id=111344"},
		{"theo", "https://www14.in.tum.de/lehre/2025SS/theo/index.html.en"},
		{"aso", "https://www.moodle.tum.de/course/view.php?id=104822"},
		{"mhunger", "https://menu.tum.sexy/"},
		{"ml", "https://www.moodle.tum.de/course/view.php?id=68785"},
		{"mbs", "https://www.moodle.tum.de/course/view.php?id=111344"},
		{"a", "https://artemis.tum.de"},
		{"", "https://tum.sexy/"},
	}
	for _, tt := range tests {
		t.Run(tt.sub, func(t *testing.T) {
			if got := Target(tt.sub); got != tt.want {
				t.Errorf("Target(%q) = %q, want %q", tt.sub, got, tt.want)
			}
		})
	}
}

func TestGroupsNameRoutesOrSynonyms(t *testing.T) {
	for _, g := range groups {
		for _, sub := range g.subs {
			_, isRoute := routes[sub]
			_, isSynonym := synonyms[sub]
			if !isRoute && !isSynonym {
				t.Errorf("group %s lists %q, which is neither a route nor a synonym", g.name, sub)
			}
		}
	}
}

func TestSpecialAndElectivesAreSorted(t *testing.T) {
	for _, g := range groups {
		if (g.name == "Special" || g.name == "Electives") && !slices.IsSorted(g.subs) {
			t.Errorf("group %s in routes.go is not in alphabetical order", g.name)
		}
	}
}

// Maps lose their literal order, so this reads the source.
func TestRoutesAndSynonymsAreSorted(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "routes.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	prev := ""
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			prev = ""
		case *ast.KeyValueExpr:
			k := n.Key.(*ast.BasicLit).Value // quoted; sorts the same for [a-z0-9-]
			if k < prev {
				t.Errorf("%s: %s should come before %s", fset.Position(n.Pos()), k, prev)
			}
			prev = k
			return false
		}
		return true
	})
}
