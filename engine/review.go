package engine

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Options are adjustable editorial limits, not a platform certification.
type Options struct {
	CPS      int    `json:"cps"`
	Width    int    `json:"width"`
	Language string `json:"language"`
}

type Review struct {
	Links  []Link  `json:"links"`
	Issues []Issue `json:"issues"`
	Shift  *int    `json:"shift,omitempty"`
}

var digits = regexp.MustCompile(`[−+\-]?[0-9]+(?:[.,][0-9]+)*[\s\x{a0}\x{202f}]*%?`)
var markup = regexp.MustCompile(`(?i)</?[ibu]>`)
var languages = map[string]string{"en": "English", "fr": "French", "es": "Spanish"}

func plain(text string) string { return html.UnescapeString(markup.ReplaceAllString(text, "")) }

// Compare multisets, not strings. Ignore ordering and decimal separators, but keep
// signs, percentages, repeated values and grouping boundaries visible for review.
func numbers(text string) []string {
	ns := digits.FindAllString(plain(text), -1)
	norm := strings.NewReplacer(",", ".", "−", "-", " ", "", "\u00a0", "", "\u202f", "", "\n", "", "\t", "", "\r", "")
	for i, n := range ns {
		ns[i] = norm.Replace(n)
	}
	slices.Sort(ns)
	return ns
}
func join(c []Cue, ids []int) string {
	parts := make([]string, len(ids))
	for j, i := range ids {
		parts[j] = c[i].Text
	}
	return strings.Join(parts, " ")
}
func Summary(ns []string) string {
	if len(ns) == 0 {
		return "none"
	}
	if len(ns) > 6 {
		return Summary(ns[:6]) + " …"
	}
	items := make([]string, len(ns))
	for i, n := range ns {
		if len(n) > 16 {
			n = n[:16] + "…"
		}
		items[i] = n
	}
	return strings.Join(items, ", ")
}
func Check(source, target []Cue, o Options) (Review, error) {
	r := Review{Links: []Link{}, Issues: []Issue{}}
	if o.CPS == 0 {
		o.CPS = 20
	}
	if o.Width == 0 {
		o.Width = 42
	}
	if o.CPS < 5 || o.CPS > 80 || o.Width < 10 || o.Width > 100 {
		return r, fmt.Errorf("Choose 5–80 characters per second and 10–100 per line.")
	}
	if o.Language != "" && languages[o.Language] == "" {
		return r, fmt.Errorf("Choose en, es, fr or leave language unset.")
	}
	if err := Validate(target); err != nil {
		return r, fmt.Errorf("Subtitles: %w", err)
	}
	if len(source) > 0 {
		if err := Validate(source); err != nil {
			return r, fmt.Errorf("Reference: %w", err)
		}
		r.Links = Align(source, target)
		if ms, ok := SuggestShift(source, target); ok && ms != 0 {
			r.Shift = &ms
		}
	} else {
		for i := range target {
			r.Links = append(r.Links, Link{[]int{}, []int{i}})
		}
	}
	right := 0
	for i, c := range target {
		flag := func(code, msg string) { r.Issues = append(r.Issues, Issue{code, msg, nil, []int{i}}) }
		txt := plain(c.Text)
		chars := 0
		widest := 0
		lines := strings.Split(txt, "\n")
		for _, line := range lines {
			n := utf8.RuneCountInString(line)
			chars += n
			widest = max(widest, n)
		}
		if i > 0 && target[right].End > c.Start {
			flag("overlap", fmt.Sprintf("Starts %d ms before cue %d ends.", target[right].End-c.Start, right+1))
		}
		if c.End > target[right].End {
			right = i
		}
		if len(lines) > 2 {
			flag("lines", fmt.Sprintf("%d lines. Try to fit the text into two.", len(lines)))
		}
		if widest > o.Width {
			flag("width", fmt.Sprintf("Longest line has %d characters. Limit is %d.", widest, o.Width))
		}
		if int64(chars)*1000 > int64(c.End-c.Start)*int64(o.CPS) {
			flag("speed", fmt.Sprintf("%.1f characters/sec. Your limit is %d.", float64(chars)*1000/float64(c.End-c.Start), o.CPS))
		}
		if o.Language != "" {
			guess := DetectLanguage(txt)
			if guess != "unknown" && guess != o.Language {
				flag("language", fmt.Sprintf("This reads like %s. Check whether it should be %s.", languages[guess], languages[o.Language]))
			}
		}
	}
	if len(source) == 0 {
		return r, nil
	}
	for _, pair := range r.Links {
		src, dst := pair.Source, pair.Target
		flag := func(code, msg string) { r.Issues = append(r.Issues, Issue{code, msg, src, dst}) }
		if len(src) == 0 {
			flag("extra", "No matching reference at this time. Check for a timing shift or added text.")
			continue
		}
		if len(dst) == 0 {
			flag("missing", "No matching subtitle here. Check the translation or insert a cue.")
			continue
		}
		a, b := join(source, src), join(target, dst)
		sa, sb := numbers(a), numbers(b)
		if !slices.Equal(sa, sb) {
			flag("numbers", fmt.Sprintf("Reference has %s. Subtitles have %s. Check the figures before exporting.", Summary(sa), Summary(sb)))
		}
		if o.Language != "" && strings.EqualFold(strings.TrimSpace(plain(a)), strings.TrimSpace(plain(b))) && utf8.RuneCountInString(a) >= 12 {
			flag("copy", "Text matches the reference. Confirm that it should stay unchanged.")
		}
	}
	return r, nil
}

type Request struct {
	Action    string  `json:"action"`
	Duration  int     `json:"duration"`
	Target    []Cue   `json:"target"`
	Source    []Cue   `json:"source"`
	TargetRaw string  `json:"targetRaw"`
	SourceRaw string  `json:"sourceRaw"`
	Options   Options `json:"options"`
	Format    string  `json:"format"`
}
type Response struct {
	Target []Cue   `json:"target,omitempty"`
	Source []Cue   `json:"source,omitempty"`
	Report *Review `json:"report,omitempty"`
	File   string  `json:"file,omitempty"`
	Error  string  `json:"error,omitempty"`
}

// Handle is shared by the WebAssembly bridge and local integration tests.
func Handle(raw string) string {
	var q Request
	var resp Response
	if err := json.Unmarshal([]byte(raw), &q); err != nil {
		resp.Error = "Invalid request."
	} else {
		resp = process(q)
	}
	out, _ := json.Marshal(resp)
	return string(out)
}
func process(q Request) Response {
	var err error
	if q.Action == "encode" {
		data, err := Encode(q.Target, q.Format)
		if err != nil {
			return Response{Error: err.Error()}
		}
		return Response{File: data}
	}
	if q.Action == "draft" {
		q.Target, err = Draft(q.TargetRaw, q.Duration, q.Options.Width, q.Options.CPS)
		if err != nil {
			return Response{Error: err.Error()}
		}
	} else if q.Action == "open" {
		q.Target, err = Parse(q.TargetRaw)
		if err != nil {
			return Response{Error: "Subtitles: " + err.Error()}
		}
		if q.SourceRaw != "" {
			q.Source, err = Parse(q.SourceRaw)
			if err != nil {
				return Response{Error: "Reference: " + err.Error()}
			}
		}
	} else if q.Action != "check" {
		return Response{Error: "Unknown action."}
	}
	r, err := Check(q.Source, q.Target, q.Options)
	if err != nil {
		return Response{Error: err.Error()}
	}
	res := Response{Report: &r}
	if q.Action == "open" || q.Action == "draft" {
		res.Source = q.Source
		res.Target = q.Target
	}
	return res
}
