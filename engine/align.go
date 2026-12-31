package engine

import "sort"

// A path ends at one matched block. Unmatched cues are free to skip, and are
// inserted at traceback. The links on a path never reuse or reorder cues.
type pathEnd struct {
	prev         *pathEnd
	score        float64
	i, j, ns, nt int
}

// prefixBest is a Fenwick tree of maximum scores, indexed by the count of
// target cues already consumed. Entry zero represents an empty matching.
type prefixBest []*pathEnd

func (f prefixBest) before(j int) *pathEnd {
	best := f[0]
	for ; j > 0; j -= j & -j {
		if f[j] != nil && f[j].score > best.score {
			best = f[j]
		}
	}
	return best
}

func (f prefixBest) add(p *pathEnd) {
	for k := p.j + p.nt; k < len(f); k += k & -k {
		if f[k] == nil || p.score > f[k].score {
			f[k] = p
		}
	}
}

// matchScore uses intersection over union of active milliseconds. For a
// split or join, every piece must earn its place. Silence between pieces
// does not count towards the intersection, and overlays aren't splits.
func matchScore(single Cue, pieces []Cue) float64 {
	length := single.End - single.Start
	if length <= 0 {
		return 0
	}
	covered, active, end := 0, 0, -1
	for _, p := range pieces {
		duration := p.End - p.Start
		if duration <= 0 {
			return 0
		}
		start := max(end, p.Start)
		if float64(start-p.Start) > .2*float64(duration) {
			return 0
		}
		inside := min(single.End, p.End) - max(single.Start, start)
		if inside <= 0 {
			return 0
		}
		if len(pieces) > 1 && float64(inside) < .60*float64(duration) {
			return 0
		}
		covered += inside
		active += p.End - start
		end = p.End
	}
	if float64(covered) < .40*float64(max(length, active)) ||
		float64(covered) < .50*float64(min(length, active)) {
		return 0
	}
	return float64(covered)/(float64(length-covered)+float64(active)) - .04*float64(len(pieces)-1)
}

// Align matches start-ordered tracks using only timings. Both sides of each
// Link contain zero-based cue positions. Empty slices indicate gaps. Callers
// must explicitly adjust timings if they want to apply a suggested shift.
func Align(source, target []Cue) []Link {
	// A running maximum, rather than a search on End, handles nested cues.
	ends := make([]int, len(target))
	end := 0
	for j, t := range target {
		end = max(end, t.End)
		ends[j] = end
	}
	tree := make(prefixBest, len(target)+1)
	tree[0] = &pathEnd{}
	// Commit each match only after all its source cues have been consumed.
	ready := make([][]*pathEnd, len(source)+1)
	for i := 0; i <= len(source); i++ {
		for _, p := range ready[i] {
			tree.add(p)
		}
		ready[i] = nil
		if i == len(source) {
			break
		}
		s := source[i]
		first := sort.Search(len(ends), func(j int) bool { return ends[j] > s.Start })
		var candidates [64]int
		count := 0
		for j := first; j < len(target) && target[j].Start < s.End; j++ {
			if target[j].End <= s.Start {
				continue
			}
			if count == len(candidates) {
				// A wall of simultaneous cues is too ambiguous to pair by time.
				count = 0
				break
			}
			candidates[count] = j
			count++
		}
		for _, j := range candidates[:count] {
			prev := tree.before(j)
			add := func(ns, nt int, score float64) {
				if score <= 0 {
					return
				}
				p := &pathEnd{prev, prev.score + score, i, j, ns, nt}
				ready[i+ns] = append(ready[i+ns], p)
			}
			for n := 1; n <= 3 && j+n <= len(target); n++ {
				add(1, n, matchScore(s, target[j:j+n]))
			}
			for n := 2; n <= 3 && i+n <= len(source); n++ {
				add(n, 1, matchScore(target[j], source[i:i+n]))
			}
		}
	}
	var path []*pathEnd
	for p := tree.before(len(target)); p.prev != nil; p = p.prev {
		path = append(path, p)
	}
	out := make([]Link, 0, len(source)+len(target))
	i, j := 0, 0
	appendLink := func(ns, nt int) {
		l := Link{Source: make([]int, ns), Target: make([]int, nt)}
		for k := range l.Source {
			l.Source[k] = i + k
		}
		for k := range l.Target {
			l.Target[k] = j + k
		}
		i += ns
		j += nt
		out = append(out, l)
	}
	gaps := func(a, b int) {
		for i < a || j < b {
			if j == b || (i < a && source[i].Start <= target[j].Start) {
				appendLink(1, 0)
			} else {
				appendLink(0, 1)
			}
		}
	}
	for k := len(path) - 1; k >= 0; k-- {
		p := path[k]
		gaps(p.i, p.j)
		appendLink(p.ns, p.nt)
	}
	gaps(len(source), len(target))
	return out
}

func distance(a, b int) int { return max(a, b) - min(a, b) }

func middle(values []int) int {
	sorted := append([]int(nil), values...)
	sort.Ints(sorted)
	return (sorted[(len(values)-1)/2] + sorted[len(values)/2]) / 2
}

// anchors collects one-to-one corroboration for a proposed offset. Both
// edges must agree. Duplicated or nearly simultaneous cues get one vote.
func anchors(source, target []Cue, shift int) []int {
	var offsets []int
	last := -1000
	first, final := len(source), -1
	for i, j := 0, 0; i < len(source) && j < len(target); {
		s, t := source[i], target[j]
		left, right := s.Start-t.Start, s.End-t.End
		if distance(left, shift) <= 160 && distance(right, shift) <= 160 {
			if s.Start-last >= 400 {
				offsets = append(offsets, (left+right)/2)
				last = s.Start
				first, final = min(first, i), i
			}
			i++
			j++
		} else if left < shift {
			i++
		} else {
			j++
		}
	}
	// A correction must be supported near both ends, even if a cut leaves
	// many confident anchors in the first part of the recording.
	if first > len(source)/5 || len(source)-1-final > len(source)/5 {
		return nil
	}
	return offsets
}

// SuggestShift returns a signed number of milliseconds to ADD to target.
// A strong, unambiguous constant displacement must persist across the track.
// No text is examined and no supplied cue is changed.
func SuggestShift(source, target []Cue) (ms int, ok bool) {
	if min(len(source), len(target)) < 4 {
		return 0, false
	}
	const limit, bin = 120000, 50
	// Vote once per source sample and offset bin. A local cluster of repeated
	// or duplicate target cues shouldn't dominate the offset estimate.
	var votes, seen [2*limit/bin + 1]int
	step := max(1, (len(source)+127)/128)
	j := 0
	for i := 0; i < len(source); i += step {
		s := source[i]
		for j < len(target) && s.Start-target[j].Start > limit {
			j++
		}
		for k := j; k < len(target); k++ {
			t := target[k]
			left, right := s.Start-t.Start, s.End-t.End
			if left < -limit {
				break
			}
			if right < -limit || right > limit || distance(left, right) > 260 {
				continue
			}
			index := (limit + (left+right)/2 + bin/2) / bin
			if seen[index] != i+1 {
				seen[index] = i + 1
				votes[index]++
			}
		}
	}
	// Triangular smoothing avoids splitting one jittered peak at a bin edge.
	var smoothed [len(votes)]int
	best := 0
	for k := range votes {
		for h := max(0, k-3); h <= min(len(votes)-1, k+3); h++ {
			smoothed[k] += (4 - distance(k, h)) * votes[h]
		}
		if smoothed[k] > smoothed[best] {
			best = k
		}
	}
	coarse := best*bin - limit
	if smoothed[best] == 0 || distance(coarse, 0) < 150 {
		return 0, false
	}
	for k, score := range smoothed {
		if distance(k, best) >= 6 && score*4 >= smoothed[best]*3 {
			return 0, false
		}
	}
	support := anchors(source, target, coarse)
	if len(support) < 4 {
		return 0, false
	}
	shift := middle(support)
	if distance(shift, 0) < 150 || target[0].Start+shift < 0 {
		return 0, false
	}
	for _, t := range target {
		if t.End+shift >= maxTrackTime {
			return 0, false
		}
	}
	support = anchors(source, target, shift)
	n := len(support)
	if n < 4 || n*10 < max(len(source), len(target))*7 {
		return 0, false
	}
	// Reject progressive drift. A single correction won't fix differing clocks.
	tail := n / 3
	if distance(middle(support[:tail]), middle(support[n-tail:])) > 90 {
		return 0, false
	}
	return shift, true
}
