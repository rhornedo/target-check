package engine

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDraftPreservesWordsAndParagraphs(t *testing.T) {
	paragraphs := []string{
		"¿Recuerdas la primera vez que fuimos al puerto? ¡Llegamos justo a tiempo!",
		"Alors, où est le capitaine\u202f? Il n’y a personne à bord\u00a0!",
		"Can you see the ferry? 🌙 Two seats < 3. R&D --> B. <i>Go</i> &copy;",
		"👩🏽‍🔬  Ecoute\u0301-moi.\tWe have time.",
	}
	for _, width := range []int{10, 16, 24, 42, 100} {
		cs, err := Draft("\ufeff"+strings.Join(paragraphs, "\r\n\r\n"), 0, width, 17)
		if err != nil {
			t.Fatal(err)
		}
		var all []string
		for i, c := range cs {
			if !utf8.ValidString(c.Text) {
				t.Fatal("invalid Unicode")
			}
			if i == 0 && c.Start != 0 || i > 0 && c.Start != cs[i-1].End || c.End-c.Start < 1000 {
				t.Errorf("bad time %+v", c)
			}
			visible := plain(c.Text)
			all = append(all, visible)
			line := strings.Split(visible, "\n")
			if len(line) > 2 {
				t.Error("more than two lines")
			}
			for _, s := range line {
				if utf8.RuneCountInString(s) > width && strings.Contains(s, " ") {
					t.Errorf("too many words on wide line %q", s)
				}
			}
		}
		if !slices.Equal(strings.Fields(strings.Join(all, " ")), strings.Fields(strings.Join(paragraphs, " "))) {
			t.Fatalf("lost words in %+v", cs)
		}
		if !strings.Contains(strings.Join(all, "|"), "capitaine\u202f?") {
			t.Errorf("broke French punctuation")
		}
		r, err := Check(nil, cs, Options{Width: width, CPS: 17})
		if err != nil {
			t.Fatal(err)
		}
		for _, issue := range r.Issues {
			if issue.Code != "width" {
				t.Errorf("unexpected issue %v", issue)
			}
		}
		for _, format := range []string{"srt", "vtt"} {
			data, err := Encode(cs, format)
			if err != nil {
				t.Fatal(err)
			}
			out, err := Parse(data)
			if err != nil || !slices.Equal(out, cs) {
				t.Errorf("failed %s roundtrip: %v", format, err)
			}
		}
	}
}

func TestDraftBreaks(t *testing.T) {
	cs, err := Draft("One.\rTwo.\n\n Three!\u2028Four\u2029Five.\n", 0, 0, 0)
	if err != nil || len(cs) != 5 || cs[0].Text != "One." || cs[1].Text != "Two." || cs[2].Text != "Three!" {
		t.Fatalf("ignored hard breaks: %v %v", cs, err)
	}
	cs, err = Draft("First, wait a minute. Then catch the train.", 0, 27, 20)
	if err != nil || len(cs) != 1 || cs[0].Text != "First, wait a minute.\nThen catch the train." {
		t.Fatalf("ignored punctuation %v %v", cs, err)
	}
	cs, err = Draft("This word is supercalifragilisticexpialidocious", 0, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Check(nil, cs, Options{Width: 10})
	if err != nil || len(r.Issues) != 1 || r.Issues[0].Code != "width" || !strings.Contains(cs[len(cs)-1].Text, "supercalifragilisticexpialidocious") {
		t.Fatalf("wide word lost or unreported %v %v", r, err)
	}
}

func TestDraftPacing(t *testing.T) {
	const transcript = "Hi.\n123456789012345678901\n1234567890123456789012345678901234567890"
	cs, err := Draft(transcript, 0, 0, 20)
	if err != nil || len(cs) != 3 || cs[0].End != 1000 || cs[1].End != 2050 || cs[2].End != 4050 {
		t.Fatalf("automatic pace %v %v", cs, err)
	}
	for _, ms := range []int{3, 123, 2999, 3000, 3357, 4049, 4050, 4051, 9876, 359999999} {
		cs, err = Draft(transcript, ms, 0, 0)
		if err != nil || len(cs) != 3 || cs[0].Start != 0 || cs[2].End != ms {
			t.Fatalf("end mismatch %v %v", cs, err)
		}
		for i, c := range cs {
			if i > 0 && c.Start != cs[i-1].End || c.End <= c.Start || ms >= 3000 && c.End-c.Start < 1000 {
				t.Fatalf("bad boundary %v", cs)
			}
		}
		if cs[2].End-cs[2].Start < cs[0].End {
			t.Errorf("long cue faster than short cue %v", cs)
		}
		r, err := Check(nil, cs, Options{})
		if err != nil || (len(r.Issues) > 0) != (ms < 4050) {
			t.Errorf("speed warnings %v at %d ms, error %v", r.Issues, ms, err)
		}
	}
}

func TestDraftLimits(t *testing.T) {
	for _, s := range []string{"", " \n  \t", "\xff", "a\x00b", strings.Repeat("🚌", 25001), strings.Repeat("Hi\n", 5001)} {
		if cs, err := Draft(s, 0, 0, 0); err == nil || cs != nil {
			t.Error("accepted invalid draft")
		}
	}
	for _, v := range [][3]int{{-1, 0, 0}, {360000000, 0, 0}, {1, 0, 0}, {0, 9, 0}, {0, 101, 0}, {0, 0, 4}, {0, 0, 81}} {
		if _, err := Draft("A\nB", v[0], v[1], v[2]); err == nil {
			t.Errorf("accepted invalid options %v", v)
		}
	}
	if cs, err := Draft(strings.Repeat("a ", 50000), 0, 100, 5); err != nil || len(cs) < 500 {
		t.Fatalf("large valid input failed %d %v", len(cs), err)
	}
}
