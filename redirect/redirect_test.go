package redirect

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func expectTarget(t *testing.T, sub, want string) {
	t.Helper()
	if got := target(sub); got != want {
		t.Errorf("target(%q)\n got: %s\nwant: %s", sub, got, want)
	}
}

func TestRouteRedirectsToTarget(t *testing.T) {
	// Example: hunger has a target and no moodle_id.
	expectTarget(t, "hunger", "https://menu.tum.sexy/")
}

func TestRouteWithTargetAndMoodleIDRedirectsToTarget(t *testing.T) {
	// Example: theo has both a target and a moodle_id.
	expectTarget(t, "theo", "https://www14.in.tum.de/lehre/2025SS/theo/index.html.en")
}

func TestRouteWithOnlyMoodleIDRedirectsToMoodleCourse(t *testing.T) {
	// Example: aso has a moodle_id and no target.
	expectTarget(t, "aso", "https://www.moodle.tum.de/course/view.php?id=104822")
}

func TestSynonymRedirectsLikeItsRoute(t *testing.T) {
	// Example: a is a synonym for artemis.
	expectTarget(t, "a", "https://artemis.tum.de")
}

func TestMPrefixRedirectsToMoodleCourse(t *testing.T) {
	// Example: gbs has both a target and a moodle_id.
	expectTarget(t, "mgbs", "https://www.moodle.tum.de/course/view.php?id=111344")
}

func TestMPrefixOnSynonymRedirectsToMoodleCourseOfItsRoute(t *testing.T) {
	// Example: bs is a synonym for gbs.
	expectTarget(t, "mbs", "https://www.moodle.tum.de/course/view.php?id=111344")
}

func TestMPrefixOnRouteWithoutMoodleIDFallsBackToTarget(t *testing.T) {
	// Example: hunger has a target and no moodle_id.
	expectTarget(t, "mhunger", "https://menu.tum.sexy/")
}

func TestRouteStartingWithMIsNotReadAsMPrefix(t *testing.T) {
	// Example: ml is a route; l (a synonym for live) must not win.
	expectTarget(t, "ml", "https://www.moodle.tum.de/course/view.php?id=68785")
}

func TestUnknownSubdomainRedirectsToFrontPage(t *testing.T) {
	expectTarget(t, "kjhdsfjkdfsgkjldsfgkjl", "https://tum.sexy/")
}

func TestEmptySubdomainRedirectsToFrontPage(t *testing.T) {
	expectTarget(t, "", "https://tum.sexy/")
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
