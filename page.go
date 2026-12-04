package main

import (
	"strings"

	"github.com/TUM-Dev/TUM.sexy/redirect"
)

// shortGroup is the most entries a section may have to be shown as a card in the grid; longer ones span the page.
const shortGroup = 12

// frontPage is the data start.html renders.
type frontPage struct {
	Short      []group // small sections, shown as cards side by side
	Long       []group // long sections, shown full width
	Others     group   // routes in no section, collapsed until searched
	Links      int
	Example    example // shown in the hero to explain what a short link does
	Tools      []tool
	Cats       bool
	ShortLinks int // links in Short, for the section index
}

// group is a section with the anchor id its heading and the jump bar link use.
type group struct {
	redirect.Section
	ID string
}

// example is a short link and the long URL it saves you from typing.
type example struct {
	Sub, Target string
}

// exampleSub is the route the hero uses as an example; its target is a long Moodle URL.
const exampleSub = "ds"

// tool is a project linked from the tools grid. Its name and description are the messages tool.Key.name and tool.Key.desc.
type tool struct {
	Key, URL, Label string
}

var tools = []tool{
	{"cal", "https://cal.tum.app/", "cal.tum.app"},
	{"menu", "https://hunger.tum.sexy", "hunger.tum.sexy"},
	{"rooms", "https://rooms.tum.sexy", "rooms.tum.sexy"},
	{"eduroam", "/eduroam.php", "eduroam.tum.sexy"},
	{"scraper", "https://github.com/Valentin-Metz/tum_video_scraper", "github.com"},
	{"artemis", "https://github.com/hruzgar/artemis-dl", "github.com"},
	{"ersti", "https://docs.google.com/document/d/1eW6DmvvKoolAWRMp6P3tMts-XWSb263Ap97LyRQ5Wno/edit?usp=sharing", "docs.google.com"},
	{"pret", "/pret/", "tum.sexy/pret"},
}

// newFrontPage sorts the sections into the page's layout. Empty sections are left out.
func newFrontPage(sections []redirect.Section, cats bool) frontPage {
	p := frontPage{Tools: tools, Cats: cats}
	p.Example = example{exampleSub, strings.TrimPrefix(redirect.Target(exampleSub), "https://")}
	for _, s := range sections {
		p.Links += len(s.Entries)
		g := group{s, anchor(s.Name)}
		switch {
		case len(s.Entries) == 0:
		case s.Name == "Others":
			p.Others = g
		case len(s.Entries) <= shortGroup:
			p.Short = append(p.Short, g)
			p.ShortLinks += len(s.Entries)
		default:
			p.Long = append(p.Long, g)
		}
	}
	return p
}

// anchor turns a section name such as "1. Semester" into an id such as "1-semester".
func anchor(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !('a' <= r && r <= 'z' || '0' <= r && r <= '9')
	}), "-")
}
