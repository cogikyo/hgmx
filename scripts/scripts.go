// Package scripts serves selected vendored and first-party scripts with ordered HTML tags.
package scripts

import (
	_ "embed"
	"fmt"
	"html/template"
	"slices"
	"strings"

	"github.com/cogikyo/hgmx/static"
)

//go:generate go run ./fetch

var (
	//go:embed vendor/htmx.min.js
	htmx []byte
	//go:embed vendor/hx-preload.js
	preload []byte
	//go:embed hgmx.js
	hgmx []byte
	//go:embed vendor/hyperscript.min.js
	hyperscript []byte
	//go:embed vendor/motion.min.js
	motion []byte
	//go:embed switcher.js
	switcher []byte
	//go:embed tabs.js
	tabs []byte
	//go:embed navigation.js
	navigation []byte
	//go:embed feedback.js
	feedback []byte
	//go:embed forms.js
	forms []byte
)

// Path is the mount prefix; keep it in the request path.
const Path = "/scripts/"

// Library selects a script from the embedded set.
type Library int

const (
	// HTMX selects the htmx runtime.
	HTMX Library = iota
	// Preload selects hx-preload and includes [HTMX] automatically.
	Preload
	// Navigation includes [HTMX] and [Preload] with newest-navigation-wins swaps.
	// Late responses from removed elements or aborted requests are dropped.
	// A newer boosted navigation or history restore drops older navigation responses.
	// Other requests are unaffected by newer navigations.
	// History restores re-send the element's hx-config headers.
	// After either swap, focus moves to main's h1 or main unless already inside main.
	//
	// A form with data-ui-search and an input with hx-get searches as the user types.
	// The script waits 200 ms after an edit, then fires ui-search on the input, so use hx-trigger="ui-search".
	// Give the input hx-include="closest form", and both the form and the input hx-sync="queue last".
	// The newest edit, submit or navigation wins.
	// The form's data-state is busy, failed or interrupted, and unset once the results match the form.
	// The form must contain a role="status" element, which gets the message for each state.
	//
	// Do not add hx-sync to body when loading Navigation.
	Navigation
	// Hyperscript selects the _hyperscript runtime.
	Hyperscript
	// Motion provides the global Motion object, not ES module exports.
	Motion
	Switcher
	Tabs
	// NavigationParts runs the bars and command search from ui/navigation; [Navigation] handles page changes.
	NavigationParts
	Feedback
	Forms
)

// Boost is the hx-boost:inherited value for [Navigation].
const Boost = "target:#main select:#main swap:'innerHTML strip show:top showTarget:body' transition:true"

var files = [...]struct {
	name string
	data []byte
}{
	HTMX:        {"htmx.min.js", htmx},
	Preload:     {"hx-preload.js", preload},
	Navigation:  {"hgmx.js", hgmx},
	Hyperscript: {"hyperscript.min.js", hyperscript},
	Motion:      {"motion.min.js", motion},
	Switcher:    {"switcher.js", switcher},
	Tabs:        {"tabs.js", tabs},

	NavigationParts: {"navigation.js", navigation},
	Feedback:        {"feedback.js", feedback},
	Forms:           {"forms.js", forms},
}

// Handler serves the selected scripts and their matching HTML tags.
// Mount it at [Path] without http.StripPrefix.
type Handler struct {
	*static.Server
	head template.HTML
}

// New adds dependencies and removes duplicate selections.
// Scripts load in [Library] declaration order, not argument order.
// Undeclared Library values panic.
func New(libs ...Library) *Handler {
	libs = slices.Clone(libs)
	if slices.Contains(libs, Navigation) {
		libs = append(libs, Preload)
	}
	if slices.Contains(libs, Preload) {
		libs = append(libs, HTMX)
	}
	slices.Sort(libs)
	libs = slices.Compact(libs)
	selected := make(map[string][]byte, len(libs))
	for _, lib := range libs {
		selected[files[lib].name] = files[lib].data
	}

	h := &Handler{Server: static.Map(Path, selected)}
	tags := make([]string, len(libs))
	for i, lib := range libs {
		url, _ := h.URL(files[lib].name)
		tags[i] = fmt.Sprintf("<script src=\"%s\" defer></script>", url)
	}
	h.head = template.HTML(strings.Join(tags, "\n"))
	return h
}

// Head returns deferred script tags for the document head.
func (h *Handler) Head() template.HTML {
	return h.head
}
