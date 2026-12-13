package main

import (
	"strings"

	"github.com/TUM-Dev/TUM.sexy/redirect"
)

// shortGroup is the most entries a section may have to be shown as a card in the grid; longer ones span the page.
const shortGroup = 12

// frontPage is the data start.html renders.
type frontPage struct {
	Short  []group // small sections, shown as cards side by side
	Long   []group // long sections, shown full width
	Others group   // routes in no section, collapsed until searched
	Tools  []tool
	Cats   bool
}

// group is a section with the anchor id of its heading.
type group struct {
	redirect.Section
	ID string
}

// tool is a project linked from the tools grid.
type tool struct {
	Name, Desc, URL, Label string
}

var tools = []tool{
	{"Calendar Proxy", "Cleans up the TUMonline iCal feed: “Tutorübung” becomes “TÜ”, and locations work in map apps.", "https://cal.tum.app/", "cal.tum.app"},
	{"TUM.Menu", "Today’s Mensa menus (Speiseplan).", "https://hunger.tum.sexy", "hunger.tum.sexy"},
	{"MI Raumbelegungen", "Room bookings in the MI building.", "https://rooms.tum.sexy", "rooms.tum.sexy"},
	{"eduroam setup", "Set up the campus Wi-Fi without leaking your password.", "/eduroam.php", "eduroam.tum.sexy"},
	{"TUM Video Scraper", "Download and jump-cut lectures from live.rbg.tum.de and Panopto.", "https://github.com/Valentin-Metz/tum_video_scraper", "github.com"},
	{"artemis-dl", "Download your Artemis programming exercises in one go.", "https://github.com/hruzgar/artemis-dl", "github.com"},
	{"Ersti Tipps", "Tips for your first semester, collected by students.", "https://docs.google.com/document/d/1eW6DmvvKoolAWRMp6P3tMts-XWSb263Ap97LyRQ5Wno/edit?usp=sharing", "docs.google.com"},
	{"Sexi Pretschi", "The tum.sexy mini game. For the break between lectures.", "/pret/", "tum.sexy/pret"},
}

// newFrontPage sorts the sections into the page's layout. Empty sections are left out.
func newFrontPage(sections []redirect.Section, cats bool) frontPage {
	p := frontPage{Tools: tools, Cats: cats}
	for _, s := range sections {
		g := group{s, anchor(s.Name)}
		switch {
		case len(s.Entries) == 0:
		case s.Name == "Others":
			p.Others = g
		case len(s.Entries) <= shortGroup:
			p.Short = append(p.Short, g)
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
