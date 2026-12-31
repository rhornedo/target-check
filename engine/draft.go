package engine

import (
	"errors"
	"fmt"
	"html"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Draft turns plain text into a first pass for editing. No sound is analyzed.
// Duration is milliseconds, or zero for the automatic reading pace.
func Draft(text string, duration int, width int, cps int) ([]Cue, error) {
	if width == 0 {
		width = 42
	}
	if cps == 0 {
		cps = 20
	}
	if width < 10 || width > 100 || cps < 5 || cps > 80 {
		return nil, errors.New("choose 10–100 characters per line and 5–80 per second")
	}
	if duration < 0 || duration >= maxTrackTime {
		return nil, errors.New("choose a clip length below 100 hours or zero for automatic timing")
	}
	if len(text) > 100000 {
		return nil, errors.New("use up to 100,000 bytes of transcript per draft")
	}
	if !utf8.ValidString(text) {
		return nil, errors.New("paste a UTF-8 plain-text transcript")
	}
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.NewReplacer("\r", "\n", "\u2028", "\n", "\u2029", "\n").Replace(text)
	var cues []Cue
	for paragraph := range strings.SplitSeq(text, "\n") {
		// Keep nonbreaking spaces, including the narrow space before French punctuation.
		words := strings.FieldsFunc(strings.TrimSpace(paragraph), func(r rune) bool {
			return r != '\u00a0' && r != '\u202f' && unicode.IsSpace(r)
		})
		if len(words) == 0 {
			continue
		}
		plan := draftLayout(words, width)
		for i := 0; i < len(words); {
			if len(cues) >= maxTrackCues {
				return nil, errors.New("draft exceeds 5,000 captions. Split your transcript into shorter sections")
			}
			choice := plan[i]
			body := strings.Join(words[i:choice.split], " ")
			if choice.split != choice.end {
				body += "\n" + strings.Join(words[choice.split:choice.end], " ")
			}
			cues = append(cues, Cue{Text: draftPlain(body)})
			i = choice.end
		}
	}
	if len(cues) == 0 {
		return nil, errors.New("paste some transcript text to create captions")
	}
	if duration != 0 && duration < len(cues) {
		return nil, fmt.Errorf("clip is too short for %d captions. Allow at least one millisecond each", len(cues))
	}
	draftTimes(cues, duration, cps)
	if err := Validate(cues); err != nil {
		return nil, err
	}
	return cues, nil
}

// Text is literal. Avoid introducing cue tags, arrows or character references
// when writing the user's words back to a subtitle file.
func draftPlain(s string) string {
	if html.UnescapeString(s) != s {
		s = strings.ReplaceAll(s, "&", "&amp;")
	}
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, "-->", "--&gt;")
}

type draftBreak struct {
	cost       int64
	split, end int
}

// The best suffix starting at word i has either one line or a first line
// followed by the best second line. Caching both states keeps the work linear
// in word count for a fixed line limit. Cost is an editorial heuristic.
func draftLayout(words []string, width int) []draftBreak {
	n := len(words)
	best, last := make([]draftBreak, n+1), make([]draftBreak, n+1)
	lengths := make([]int, n)
	pauses := make([]int, n)
	punct := make([]bool, n)
	for i, w := range words {
		lengths[i] = utf8.RuneCountInString(w)
		first, _ := utf8.DecodeRuneInString(w)
		punct[i] = strings.ContainsRune(",.:;!?…", first)
		r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(w, "”’\"'»)]}"))
		switch r {
		case '.', '!', '?', '…':
			pauses[i] = 2
		case ',', ':', ';', '—', '–':
			pauses[i] = 1
		}
	}
	// Never make a fresh caption solely to save a few columns. Use
	// punctuation to choose between otherwise similar boundary positions.
	for i := n - 1; i >= 0; i-- {
		best[i].cost = 1 << 60
		last[i].cost = 1 << 60
		cols := -1
		for j := i + 1; j <= n; j++ {
			cols += 1 + lengths[j-1]
			if cols > width && j > i+1 {
				break
			}
			space := max(0, width-cols)
			rag := int64(1000 * space * space / (width * width))
			if j < n && punct[j] {
				rag += 4000
			}
			pause := pauses[j-1]
			if j == n {
				pause = 2
			}
			endPenalty := [3]int64{1350, 380, 0}[pause]
			end := endPenalty + best[j].cost
			if cost := rag + end; cost < last[i].cost {
				last[i] = draftBreak{cost, j, j}
			}
			if cost := 850 + rag + end; cost < best[i].cost {
				best[i] = draftBreak{cost, j, j}
			}
			if j < n {
				breakPenalty := [3]int64{260, 50, 0}[pause]
				cost := 850 + 180 + breakPenalty + rag + last[j].cost
				if cost < best[i].cost {
					best[i] = draftBreak{cost, j, last[j].end}
				}
			}
		}
	}
	return best
}

// Allocate whole milliseconds from cumulative boundaries to avoid rounding
// drift. Short clips retain one second per caption whenever possible.
func draftTimes(cues []Cue, duration, cps int) {
	weights := make([]int64, len(cues))
	var total int64
	for i, c := range cues {
		chars := utf8.RuneCountInString(strings.ReplaceAll(plain(c.Text), "\n", ""))
		weights[i] = max(1000, int64((1000*chars+cps-1)/cps))
		total += weights[i]
	}
	if duration == 0 {
		duration = int(total)
	}
	base := 0
	if int64(duration) < total {
		if duration >= 1000*len(cues) {
			base = 1000
			total -= int64(base * len(cues))
			for i := range weights {
				weights[i] -= 1000
			}
		} else {
			base = 1
		}
	}
	budget := int64(duration - base*len(cues))
	var cumulative int64
	start := 0
	for i, w := range weights {
		cumulative += w
		end := base*(i+1) + int(budget*cumulative/total)
		cues[i].Start = start
		cues[i].End = end
		start = end
	}
}
