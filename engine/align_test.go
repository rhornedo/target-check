package engine

import (
	"math/rand"
	"reflect"
	"testing"
)

// makeTrack turns alternating start/end times in milliseconds into cues.
func makeTrack(ms ...int) []Cue {
	out := make([]Cue, 0, len(ms)/2)
	for i := 0; i < len(ms); i += 2 {
		out = append(out, Cue{Start: ms[i], End: ms[i+1], Text: "Sample"})
	}
	return out
}

func translateTime(in []Cue, ms int) []Cue {
	out := append([]Cue(nil), in...)
	for i := range out {
		out[i].Start += ms
		out[i].End += ms
	}
	return out
}

func TestAlignmentGapsAndGroups(t *testing.T) {
	src := makeTrack(10, 1020, 1500, 2100, 2500, 5200, 5400, 6100, 6200, 7300, 7500, 8000)
	dst := makeTrack(40, 1000, 2500, 3200, 3250, 4100, 4180, 5220, 5480, 7350, 7900, 9200)
	want := []Link{
		{[]int{0}, []int{0}},
		{[]int{1}, []int{}},
		{[]int{2}, []int{1, 2, 3}},
		{[]int{3, 4}, []int{4}},
		{[]int{5}, []int{}},
		{[]int{}, []int{5}},
	}
	if got := Align(src, dst); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for i, x := range want {
		want[i] = Link{x.Target, x.Source}
	}
	if got := Align(dst, src); !reflect.DeepEqual(got, want) {
		t.Errorf("reverse got %v, want %v", got, want)
	}
}

func TestAlignmentBoundariesAndOverlays(t *testing.T) {
	for _, tt := range []struct {
		name string
		a, b []Cue
		want []Link
	}{
		{"end touches start", makeTrack(0, 900), makeTrack(900, 1200), []Link{{[]int{0}, []int{}}, {[]int{}, []int{0}}}},
		{"better local fit", makeTrack(0, 1000, 230, 1190), makeTrack(230, 1190), []Link{{[]int{0}, []int{}}, {[]int{1}, []int{0}}}},
		{"two voices", makeTrack(0, 1700, 280, 710), makeTrack(0, 1700, 280, 710), []Link{{[]int{0}, []int{0}}, {[]int{1}, []int{1}}}},
		{"silence inside", makeTrack(0, 600, 3100, 3600), makeTrack(0, 3600), []Link{{[]int{0}, []int{}}, {[]int{}, []int{0}}, {[]int{1}, []int{}}}},
		{"nested target intervals", makeTrack(300, 1400), makeTrack(0, 1400, 20, 120, 100, 190), []Link{{[]int{0}, []int{0}}, {[]int{}, []int{1}}, {[]int{}, []int{2}}}},
		{"no reference", nil, makeTrack(0, 700), []Link{{[]int{}, []int{0}}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Align(tt.a, tt.b); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestShiftEvidence(t *testing.T) {
	src := makeTrack(3000, 4200, 5000, 6100, 6900, 9200, 10700, 12000, 12340, 13700, 14000, 17200, 17300, 18500, 19000, 19900)
	for _, d := range []int{-2750, 620, 117000} {
		dst := translateTime(src, d)
		got, ok := SuggestShift(src, dst)
		if !ok || got != -d {
			t.Fatalf("added %d, correction (%d, %t)", d, got, ok)
		}
	}
	dst := translateTime(src, 780)
	dst = append(dst[:4], dst[5:]...)
	dst[5].Start += 83
	dst[1].End -= 35
	if got, ok := SuggestShift(src, dst); !ok || got != -780 {
		t.Fatalf("jittered, missing cue: %d %t", got, ok)
	}
}

func TestShiftAbstains(t *testing.T) {
	src := makeTrack(3000, 4200, 5000, 6100, 6900, 9200, 10700, 12000, 12340, 13700, 14000, 17200, 17300, 18500, 19000, 19900)
	drift := translateTime(src, 670)
	for i := range drift {
		drift[i].Start += 34 * i
		drift[i].End += 34 * i
	}
	cut := append(translateTime(src[:6], 700), translateTime(src[6:], 3000)...)
	periodic := makeTrack(0, 1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000)
	repeated := makeTrack(0, 500, 0, 500, 0, 500, 0, 500)
	tail := append(translateTime(src, -500), Cue{Start: maxTrackTime - 900, End: maxTrackTime - 200})
	for _, tt := range []struct {
		name string
		a, b []Cue
	}{
		{"aligned", src, src}, {"small offset", src, translateTime(src, 110)}, {"only three", src[:3], translateTime(src[:3], 500)},
		{"repetitive", periodic, translateTime(periodic, 950)}, {"duplicates", repeated, translateTime(repeated, 900)},
		{"clock drift", src, drift}, {"cut", src, cut},
		{"before zero", src, append(makeTrack(100, 950), translateTime(src, 680)...)},
		{"after maximum", src, tail}, {"outside search", src, translateTime(src, 125000)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := SuggestShift(tt.a, tt.b); ok {
				t.Errorf("unexpected adjustment %d", got)
			}
		})
	}
}

func TestAlignLongRecording(t *testing.T) {
	var cues []Cue
	for i := 0; i < 5000; i++ {
		cues = append(cues, Cue{i * 4200, i*4200 + 1500 + i%257, "Line"})
	}
	got := Align(cues, cues)
	if len(got) != len(cues) {
		t.Fatalf("%d links", len(got))
	}
	for i, l := range got {
		if len(l.Source) != 1 || len(l.Target) != 1 || l.Source[0] != i || l.Target[0] != i {
			t.Fatalf("cue %d, got %v", i, l)
		}
	}
}

func BenchmarkAlign5000(b *testing.B) {
	var cues []Cue
	for i := 0; i < 5000; i++ {
		cues = append(cues, Cue{i * 2400, i*2400 + 1500, "A"})
	}
	for b.Loop() {
		Align(cues, cues)
	}
}

func checkCoverage(t *testing.T, links []Link, ns, nt int) {
	t.Helper()
	i, j := 0, 0
	for _, l := range links {
		if l.Source == nil || l.Target == nil || len(l.Source)+len(l.Target) == 0 || min(len(l.Source), len(l.Target)) > 1 || max(len(l.Source), len(l.Target)) > 3 {
			t.Fatalf("invalid group %v", l)
		}
		for _, id := range l.Source {
			if id != i {
				t.Fatalf("source %d, want %d", id, i)
			}
			i++
		}
		for _, id := range l.Target {
			if id != j {
				t.Fatalf("target %d, want %d", id, j)
			}
			j++
		}
	}
	if i != ns || j != nt {
		t.Fatalf("covered (%d,%d), want (%d,%d)", i, j, ns, nt)
	}
}

func TestAlignmentCoverage(t *testing.T) {
	rng := rand.New(rand.NewSource(38))
	draw := func() []Cue {
		cues := make([]Cue, rng.Intn(90))
		start := 0
		for i := range cues {
			start += rng.Intn(300)
			cues[i] = Cue{start, start + 1 + rng.Intn(2500), "Line"}
		}
		return cues
	}
	for k := 0; k < 500; k++ {
		a, b := draw(), draw()
		checkCoverage(t, Align(a, b), len(a), len(b))
	}
	wall := make([]Cue, 5000)
	for i := range wall {
		wall[i] = Cue{0, 700, "Overlay"}
	}
	checkCoverage(t, Align(wall, wall), 5000, 5000)
}

// syntheticTrack creates known temporal groups, then perturbs translation
// times. There is no text signal for the matcher or the baseline.
func syntheticTrack(r *rand.Rand, offset, jitter int) (src, dst []Cue, truth []Link) {
	add := func(track *[]Cue, start, length, n int) []int {
		ids := make([]int, n)
		for i := 0; i < n; i++ {
			a, b := start+i*length/n, start+(i+1)*length/n
			ids[i] = len(*track)
			*track = append(*track, Cue{a, b - 40, "Example"})
		}
		return ids
	}
	start := 4000
	for k := 0; k < 60; k++ {
		n, m := 1, 1
		switch x := r.Intn(100); {
		case x < 3:
			n = 0
		case x < 6:
			m = 0
		case x < 13:
			n = 2 + r.Intn(2)
		case x < 20:
			m = 2 + r.Intn(2)
		}
		duration := 1500 + r.Intn(3200)
		delta := offset + r.Intn(2*jitter+1) - jitter
		truth = append(truth, Link{add(&src, start, duration, n), add(&dst, start+delta, duration, m)})
		start += duration + 150 + r.Intn(1250)
	}
	return
}

// A practical baseline picks the strongest remaining one-to-one overlap,
// moving only forward. It uses exactly the same overlap score as Align.
func greedyPairs(a, b []Cue) []Link {
	var out []Link
	j := 0
	for i, src := range a {
		best, score := -1, 0.0
		for k := j; k < len(b) && b[k].Start < src.End; k++ {
			if p := matchScore(src, b[k:k+1]); p > score {
				best, score = k, p
			}
		}
		if best < 0 {
			out = append(out, Link{[]int{i}, []int{}})
			continue
		}
		for ; j < best; j++ {
			out = append(out, Link{[]int{}, []int{j}})
		}
		out = append(out, Link{[]int{i}, []int{best}})
		j++
	}
	for ; j < len(b); j++ {
		out = append(out, Link{[]int{}, []int{j}})
	}
	return out
}

type tally struct{ right, guesses, want, foundGaps, flaggedGaps, gaps int }

func (x *tally) record(truth, links []Link) {
	index := func(l Link) [4]int {
		k := [4]int{-1, len(l.Source), -1, len(l.Target)}
		if len(l.Source) > 0 {
			k[0] = l.Source[0]
		}
		if len(l.Target) > 0 {
			k[2] = l.Target[0]
		}
		return k
	}
	labels := map[[4]int]bool{}
	for _, l := range truth {
		labels[index(l)] = true
		if len(l.Source)*len(l.Target) == 0 {
			x.gaps++
		} else {
			x.want++
		}
	}
	for _, l := range links {
		if len(l.Source)*len(l.Target) == 0 {
			x.flaggedGaps++
			if labels[index(l)] {
				x.foundGaps++
			}
		} else {
			x.guesses++
			if labels[index(l)] {
				x.right++
			}
		}
	}
}

func TestSyntheticTimingStudy(t *testing.T) {
	for _, scenario := range []struct{ offset, jitter int }{{0, 60}, {0, 450}, {1250, 60}} {
		r := rand.New(rand.NewSource(2718))
		var greedy, raw, adjusted tally
		offered, within := 0, 0
		for i := 0; i < 100; i++ {
			a, b, truth := syntheticTrack(r, scenario.offset, scenario.jitter)
			baseline := greedyPairs(a, b)
			checkCoverage(t, baseline, len(a), len(b))
			greedy.record(truth, baseline)
			links := Align(a, b)
			checkCoverage(t, links, len(a), len(b))
			raw.record(truth, links)
			if shift, ok := SuggestShift(a, b); ok {
				offered++
				if distance(shift, -scenario.offset) <= 30 {
					within++
				}
				links = Align(a, translateTime(b, shift))
			}
			adjusted.record(truth, links)
		}
		t.Logf("offset %d jitter ±%d. Suggestions %d/100, within 30 ms %d", scenario.offset, scenario.jitter, offered, within)
		for _, item := range []struct {
			label string
			count tally
		}{{"greedy", greedy}, {"raw", raw}, {"with suggestion", adjusted}} {
			x := item.count
			t.Logf("%s: %d right / %d linked / %d expected, precision %.2f%% recall %.2f%%, gaps found %d/%d, flagged %d", item.label, x.right, x.guesses, x.want, 100*float64(x.right)/float64(x.guesses), 100*float64(x.right)/float64(x.want), x.foundGaps, x.gaps, x.flaggedGaps)
		}
		if within != offered || (scenario.offset == 0 && offered > 0) {
			t.Error("unsafe correction")
		}
		if scenario.offset != 0 && (offered < 40 || adjusted.right <= raw.right) {
			t.Error("poor recovery")
		}
		if scenario.offset == 0 && (raw.right < raw.want*90/100 || raw.right <= greedy.right) {
			t.Error("poor grouping")
		}
	}
}
