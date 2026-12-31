package engine

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxTrackBytes = 2 << 20
	maxTrackCues  = 5000
	maxTrackTime  = 100 * 60 * 60 * 1000
)

// Parse accepts one UTF-8, plain-text track. Cue order is significant. Sorting
// malformed input would obscure the original cue numbers in review findings.
func Parse(raw string) ([]Cue, error) {
	if len(raw) > maxTrackBytes {
		return nil, errors.New("subtitle file exceeds 2 MiB")
	}
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
		return nil, errors.New("save the subtitle file as UTF-8 text without NUL characters")
	}
	raw = strings.TrimPrefix(raw, "\ufeff")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")

	// Consume one line at a time. A file full of line breaks shouldn't
	// allocate a slice entry for each one in the browser.
	line := 0
	next := func() string {
		var value string
		value, raw, _ = strings.Cut(raw, "\n")
		line++
		return value
	}
	var cues []Cue
	vtt := false
	for raw != "" {
		row := strings.TrimSpace(next())
		if row == "" {
			continue
		}
		if !vtt && len(cues) == 0 && (row == "WEBVTT" || strings.HasPrefix(row, "WEBVTT ") || strings.HasPrefix(row, "WEBVTT\t")) {
			if strings.Contains(row, "-->") {
				return nil, fmt.Errorf("line %d: put WEBVTT on a line before the first cue", line)
			}
			vtt = true
			if raw != "" && strings.TrimSpace(next()) != "" {
				return nil, fmt.Errorf("line %d: expected a blank line after WEBVTT. Header metadata is unsupported", line)
			}
			continue
		}
		if len(cues) == maxTrackCues {
			return nil, fmt.Errorf("line %d: split the track into files of up to 5,000 cues", line)
		}
		if !strings.Contains(row, "-->") {
			if vtt && (row == "NOTE" || strings.HasPrefix(row, "NOTE ") || strings.HasPrefix(row, "NOTE\t") || row == "STYLE" || row == "REGION" || strings.HasPrefix(row, "X-TIMESTAMP-MAP")) {
				return nil, fmt.Errorf("line %d: export plain WebVTT without notes, styles, regions or timestamp maps", line)
			}
			if !vtt && strings.Trim(row, "0123456789") != "" {
				return nil, fmt.Errorf("line %d: expected an SRT number or timing line. WebVTT requires a WEBVTT header", line)
			}
			if raw == "" {
				return nil, fmt.Errorf("line %d: missing timing after cue ID", line)
			}
			row = strings.TrimSpace(next())
		}

		at := line
		a, b, ok := strings.Cut(row, "-->")
		b = strings.TrimSpace(b)
		if !ok || b == "" || strings.IndexFunc(b, unicode.IsSpace) >= 0 {
			return nil, fmt.Errorf("line %d: expected start --> end without cue settings or positioning", line)
		}
		start, e1 := parseTimestamp(strings.TrimSpace(a), vtt)
		end, e2 := parseTimestamp(b, vtt)
		if e1 != nil || e2 != nil {
			pattern := "HH:MM:SS,mmm"
			if vtt {
				pattern = "HH:MM:SS.mmm or MM:SS.mmm"
			}
			return nil, fmt.Errorf("line %d: invalid timestamp. Use %s, with minutes and seconds under 60", line, pattern)
		}

		// Keep the original line breaks and spaces inside the caption.
		body := raw
		size := 0
		for raw != "" {
			offset := len(body) - len(raw)
			s := next()
			if strings.TrimSpace(s) == "" {
				break
			}
			size = offset + len(s)
		}
		cue := Cue{Start: start, End: end, Text: body[:size]}
		if err := checkCue(cue, cues); err != nil {
			return nil, fmt.Errorf("cue %d (timing on line %d): %w", len(cues)+1, at, err)
		}
		cues = append(cues, cue)
	}
	if len(cues) == 0 {
		return nil, errors.New("no subtitles found. Choose a non-empty SRT or WebVTT file")
	}
	return cues, nil
}

// Milliseconds only. No rounding or dependence on local clock settings.
var trackClock = regexp.MustCompile(`^(?:([0-9]{2}):)?([0-5][0-9]):([0-5][0-9])([,.])([0-9]{3})$`)

func parseTimestamp(s string, vtt bool) (int, error) {
	m := trackClock.FindStringSubmatch(s)
	if m == nil || (vtt && m[4] != ".") || (!vtt && m[1] == "") {
		return 0, errors.New("invalid clock")
	}
	h, _ := strconv.Atoi(m[1]) // Omitted hours in a short VTT clock mean zero.
	min, _ := strconv.Atoi(m[2])
	sec, _ := strconv.Atoi(m[3])
	ms, _ := strconv.Atoi(m[5])
	return ((h*60+min)*60+sec)*1000 + ms, nil
}

// Validate applies the same rules to edits, imports and batch jobs.
// Overlaps are legal and are left to the reviewer.
func Validate(cues []Cue) error {
	if len(cues) < 1 || len(cues) > maxTrackCues {
		return errors.New("a track needs 1 to 5,000 cues")
	}
	bytes := 0
	for i, c := range cues {
		if len(c.Text) > maxTrackBytes-bytes {
			return errors.New("subtitle text exceeds 2 MiB")
		}
		bytes += len(c.Text)
		if err := checkCue(c, cues[:i]); err != nil {
			return fmt.Errorf("cue %d: %w", i+1, err)
		}
	}
	return nil
}

func checkCue(c Cue, previous []Cue) error {
	if c.Start < 0 || c.End <= c.Start || c.End >= maxTrackTime {
		return errors.New("start must be nonnegative and end must be later than start and below 100 hours")
	}
	if len(previous) > 0 && previous[len(previous)-1].Start > c.Start {
		return errors.New("start time is earlier than the previous cue's start")
	}
	if !utf8.ValidString(c.Text) {
		return errors.New("text must be UTF-8")
	}
	if strings.Contains(c.Text, "-->") {
		return errors.New("unexpected --> in caption text. Check for a missing blank line between cues")
	}
	if strings.Contains(c.Text, "{\\") {
		return errors.New("remove ASS override tags or export plain captions")
	}
	for line := range strings.SplitSeq(c.Text, "\n") {
		if strings.TrimSpace(line) == "" {
			return errors.New("a caption needs text on every line. Blank lines separate cues")
		}
	}
	return checkEmphasis(c.Text)
}

// This is a lossless subset for cue text, not an HTML sanitizer. Callers
// must display text through a text node and never as executable HTML.
func checkEmphasis(s string) error {
	var stack []byte
	visible := false
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r == '<' {
			closing := strings.HasPrefix(s, "</")
			s = s[1:]
			if closing {
				s = s[1:]
			}
			if len(s) < 2 || s[1] != '>' || (s[0] != 'b' && s[0] != 'u' && s[0] != 'i') {
				return errors.New("only simple <b>, <i> and <u> tags are supported. Use &lt; for a literal less-than sign")
			}
			if closing {
				if len(stack) == 0 || stack[len(stack)-1] != s[0] {
					return errors.New("mismatched closing emphasis tag")
				}
				stack = stack[:len(stack)-1]
			} else {
				stack = append(stack, s[0])
			}
			s = s[2:]
			continue
		}
		if (unicode.IsControl(r) && r != '\n' && r != '\t') || r == '\u2028' || r == '\u2029' {
			return errors.New("unsupported control character. Use a single line feed for a caption break")
		}
		if !unicode.IsSpace(r) && !unicode.Is(unicode.Cf, r) {
			visible = true
		}
		s = s[n:]
	}
	if len(stack) > 0 {
		return errors.New("close each emphasis tag within its cue")
	}
	if !visible {
		return errors.New("caption has no visible text")
	}
	return nil
}

func subtitleClock(ms int, sep byte) string {
	return fmt.Sprintf("%02d:%02d:%02d%c%03d", ms/3600000, ms/60000%60, ms/1000%60, sep, ms%1000)
}

// Encode normalizes to LF, renumbers SRT cues and uses anonymous WebVTT cues.
// Original IDs and header descriptions are not part of Cue.
func Encode(cues []Cue, format string) (string, error) {
	if format != "srt" && format != "vtt" {
		return "", errors.New("choose srt or vtt for export")
	}
	if err := Validate(cues); err != nil {
		return "", err
	}
	var out strings.Builder
	sep := byte(',')
	if format == "vtt" {
		out.WriteString("WEBVTT\n\n")
		sep = '.'
	}
	for i, c := range cues {
		if format == "srt" {
			fmt.Fprintln(&out, i+1)
		}
		fmt.Fprintf(&out, "%s --> %s\n%s\n\n", subtitleClock(c.Start, sep), subtitleClock(c.End, sep), c.Text)
		if out.Len() > maxTrackBytes {
			return "", errors.New("formatted subtitle file exceeds 2 MiB. Export a shorter track")
		}
	}
	return out.String(), nil
}
