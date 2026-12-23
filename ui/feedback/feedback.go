package feedback

import (
	"fmt"
	"maps"
	"strconv"

	"github.com/a-h/templ"
)

type Tone string

const (
	Neutral Tone = ""
	Info    Tone = "info"
	Success Tone = "success"
	Warning Tone = "warning"
	Danger  Tone = "danger"
)

func (t Tone) Attrs(extra ...templ.Attributes) templ.Attributes {
	out := mergeAttrs(extra...)
	if t != Neutral {
		if out == nil {
			out = templ.Attributes{}
		}
		out["data-tone"] = string(t)
	}
	return out
}

type DialogProps struct {
	ID          string
	Title       string
	Description string
	CloseLabel  string
	ClosedBy    string
	Attrs       templ.Attributes
}

func DialogTrigger(id string, extra ...templ.Attributes) templ.Attributes {
	out := mergeAttrs(extra...)
	if out == nil {
		out = templ.Attributes{}
	}
	if id != "" {
		out["commandfor"] = id
		out["command"] = "show-modal"
	}
	return out
}

func DialogClose(id string, extra ...templ.Attributes) templ.Attributes {
	out := mergeAttrs(extra...)
	if out == nil {
		out = templ.Attributes{}
	}
	if id != "" {
		out["commandfor"] = id
		out["command"] = "close"
	}
	return out
}

type PopoverProps struct {
	ID         string
	Title      string
	CloseLabel string
	Attrs      templ.Attributes
}

func PopoverTrigger(id string, extra ...templ.Attributes) templ.Attributes {
	out := mergeAttrs(extra...)
	if out == nil {
		out = templ.Attributes{}
	}
	if id != "" {
		out["popovertarget"] = id
	}
	return out
}

func PopoverClose(id string, extra ...templ.Attributes) templ.Attributes {
	out := mergeAttrs(extra...)
	if out == nil {
		out = templ.Attributes{}
	}
	if id != "" {
		out["popovertarget"] = id
		out["popovertargetaction"] = "hide"
	}
	return out
}

type ProgressProps struct {
	ID            string
	Label         string
	Detail        string
	Value         int
	Max           int
	Indeterminate bool
	Attrs         templ.Attributes
}

type BlankState string

const (
	Empty BlankState = ""
	Wait  BlankState = "wait"
	Fault BlankState = "fault"
)

type BlankProps struct {
	State BlankState
	Title string
	Note  string
	Fill  bool
	Attrs templ.Attributes
}

func mergeAttrs(sets ...templ.Attributes) templ.Attributes {
	var out templ.Attributes
	for _, s := range sets {
		if len(s) == 0 {
			continue
		}
		if out == nil {
			out = make(templ.Attributes, len(s))
		}
		maps.Copy(out, s)
	}
	return out
}

func idAttr(id, suffix string) templ.Attributes {
	if id == "" {
		return nil
	}
	return templ.Attributes{"id": id + suffix}
}

func closeLabel(label string) string {
	if label == "" {
		return "Close"
	}
	return label
}

func dialogAttrs(p DialogProps) templ.Attributes {
	out := mergeAttrs(p.Attrs)
	if out == nil {
		out = templ.Attributes{}
	}
	if p.ID != "" {
		out["id"] = p.ID
	}
	closedBy := p.ClosedBy
	if closedBy == "" {
		closedBy = "any"
	}
	if _, ok := out["closedby"]; !ok {
		out["closedby"] = closedBy
	}
	if p.Title != "" && p.ID != "" {
		if _, ok := out["aria-labelledby"]; !ok {
			out["aria-labelledby"] = p.ID + "-title"
		}
	}
	if p.Description != "" && p.ID != "" {
		if _, ok := out["aria-describedby"]; !ok {
			out["aria-describedby"] = p.ID + "-desc"
		}
	}
	return out
}

func popoverAttrs(p PopoverProps) templ.Attributes {
	out := mergeAttrs(p.Attrs)
	if out == nil {
		out = templ.Attributes{}
	}
	if p.ID != "" {
		out["id"] = p.ID
	}
	if p.Title != "" && p.ID != "" {
		if _, ok := out["aria-labelledby"]; !ok {
			out["aria-labelledby"] = p.ID + "-title"
		}
	}
	return out
}

func blankAttrs(p BlankProps) templ.Attributes {
	out := mergeAttrs(p.Attrs)
	if out == nil {
		out = templ.Attributes{}
	}
	if p.State != Empty {
		out["data-state"] = string(p.State)
	}
	if p.Fill {
		out["data-fill"] = true
	}
	return out
}

func progressState(p ProgressProps) (state string, val, maxVal int, detail string) {
	if p.Indeterminate || p.Max <= 0 {
		return "indeterminate", 0, 0, p.Detail
	}
	val = min(max(p.Value, 0), p.Max)
	maxVal = p.Max
	state = "determinate"
	if val == maxVal {
		state = "complete"
	}
	detail = p.Detail
	if detail == "" {
		detail = fmt.Sprintf("%d of %d", val, maxVal)
	}
	return state, val, maxVal, detail
}

func progressBarAttrs(p ProgressProps, determinate bool, val, maxVal int, detail string) templ.Attributes {
	out := templ.Attributes{}
	if p.ID != "" {
		out["id"] = p.ID
	} else if p.Label != "" {
		out["aria-label"] = p.Label
	}
	if determinate {
		out["value"] = strconv.Itoa(val)
		out["max"] = strconv.Itoa(maxVal)
	}
	if detail != "" {
		out["aria-valuetext"] = detail
	}
	return out
}
