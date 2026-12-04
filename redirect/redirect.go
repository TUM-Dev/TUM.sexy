// Package redirect sends each *.tum.sexy subdomain to its target.
package redirect

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
)

// route is a subdomain's target URL, Moodle course, or both.
type route struct {
	Description string `json:"description"`
	Target      string `json:"target,omitempty"`
	MoodleID    string `json:"moodle_id,omitempty"`
}

// group is a front page heading and its subdomains.
type group struct {
	name string
	subs []string
}

// Serve redirects to the target of the request's subdomain, or serves the route table on json.tum.sexy.
func Serve(w http.ResponseWriter, r *http.Request) {
	sub, _, _ := strings.Cut(r.Host, ".")
	if sub == "json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(routes)
		return
	}
	http.Redirect(w, r, Target(sub), http.StatusFound)
}

// Target returns where sub.tum.sexy redirects. Synonyms resolve to their route, an m prefix picks
// the Moodle course, and unknown subdomains go to the front page.
func Target(sub string) string {
	moodle := false
	if name, ok := synonyms[sub]; ok {
		sub = name
	} else if _, ok := routes[sub]; !ok && len(sub) > 1 && sub[0] == 'm' {
		sub, moodle = sub[1:], true
		if name, ok := synonyms[sub]; ok {
			sub = name
		}
	}
	r := routes[sub]
	switch {
	case r.MoodleID != "" && (moodle || r.Target == ""):
		return "https://www.moodle.tum.de/course/view.php?id=" + r.MoodleID
	case r.Target != "":
		return r.Target
	default:
		return "https://tum.sexy/"
	}
}

// Entry is a route as listed on the front page.
type Entry struct {
	Sub, Description string
}

// Section is a front page heading and the routes listed under it.
type Section struct {
	Name    string
	Entries []Entry
}

// Sections returns the front page sections, then Others with every route not in one.
func Sections() []Section {
	var list []Section
	listed := make(map[string]bool)
	for _, g := range groups {
		sec := Section{Name: g.name}
		for _, sub := range g.subs {
			sec.Entries = append(sec.Entries, Entry{sub, description(sub)})
			listed[sub] = true
		}
		list = append(list, sec)
	}
	others := Section{Name: "Others"}
	for _, sub := range slices.Sorted(maps.Keys(routes)) {
		if !listed[sub] {
			others.Entries = append(others.Entries, Entry{sub, routes[sub].Description})
		}
	}
	return append(list, others)
}

// description returns sub's description; a synonym listed in a group has none of its own, so it borrows its route's.
func description(sub string) string {
	if name, ok := synonyms[sub]; ok {
		return routes[name].Description
	}
	return routes[sub].Description
}
