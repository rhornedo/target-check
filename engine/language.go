package engine

import (
	"embed"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

//go:embed training/*.txt
var languageTraining embed.FS

type trigram [3]rune
type languageScores [3]float64

var (
	languageCodes = [...]string{"en", "es", "fr"}
	// Ignore subtitle formatting, WebVTT speaker tags, and bracketed sound cues.
	ignoredCaptionText = regexp.MustCompile(`<[^>]*>|\[[^\]]*\]|\{\\[^}]*\}|&[a-zA-Z]+;`)
	languageModel      = trainLanguages()
)

func captionWords(text string) []string {
	text = ignoredCaptionText.ReplaceAllString(text, " ")
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) })
}

// Each letter votes once, with zero as the word boundary on either side.
func forTrigrams(word string, visit func(trigram)) {
	var left, middle rune
	for _, r := range word {
		if middle != 0 {
			visit(trigram{left, middle, r})
		}
		left, middle = middle, r
	}
	if middle != 0 {
		visit(trigram{left, middle, 0})
	}
}

// Estimate a categorical distribution per language from embedded examples.
// Compute log probabilities just once. Inference uses only lookups and addition.
func trainLanguages() map[trigram]languageScores {
	counts := make(map[trigram]languageScores)
	var totals languageScores
	for i, code := range languageCodes {
		corpus, err := languageTraining.ReadFile("training/" + code + ".txt")
		// Missing embedded data indicates a packaging error.
		if err != nil {
			panic(err)
		}
		for _, word := range captionWords(string(corpus)) {
			forTrigrams(strings.ToLower(word), func(g trigram) {
				c := counts[g]
				c[i]++
				totals[i]++
				counts[g] = c
			})
		}
	}
	const smoothing = .5
	for g, c := range counts {
		for i, n := range c {
			c[i] = math.Log((n + smoothing) / (totals[i] + smoothing*float64(len(counts))))
		}
		counts[g] = c
	}
	return counts
}

// DetectLanguage returns "en", "es", "fr", or "unknown". It flags possible
// language mismatches in conversation, without grading translation quality.
func DetectLanguage(text string) string {
	if len(text) > 16384 {
		return "unknown"
	}
	words := captionWords(text)
	if len(words) < 3 {
		return "unknown"
	}
	hasLower := slices.ContainsFunc(words, func(w string) bool { return strings.IndexFunc(w, unicode.IsLower) >= 0 })
	seen := make(map[string]bool, len(words))
	var scores languageScores
	letters, matched, informative := 0, 0, 0
	for i, word := range words {
		initial, _ := utf8.DecodeRuneInString(word)
		// Names in running text are weak language evidence. All-caps cues
		// are common, so retain their vocabulary.
		if i > 0 && hasLower && unicode.IsUpper(initial) && word != "I" {
			continue
		}
		word = strings.ToLower(word)
		if seen[word] {
			continue
		}
		seen[word] = true
		var local languageScores
		size, known := 0, 0
		forTrigrams(word, func(g trigram) {
			size++
			p, ok := languageModel[g]
			if !ok {
				return
			}
			known++
			for j := range p {
				local[j] += p[j]
			}
		})
		letters += size
		matched += known
		if known == 0 {
			continue
		}
		informative++
		// A long technical term should not outweigh several function words.
		for j := range local {
			scores[j] += local[j] / float64(size)
		}
	}
	if letters < 10 || informative < 3 || matched*5 < letters*2 {
		return "unknown"
	}
	best, next := 0, 1
	if scores[next] > scores[best] {
		best, next = next, best
	}
	if scores[2] > scores[best] {
		best, next = 2, best
	} else if scores[2] > scores[next] {
		next = 2
	}
	if scores[best]-scores[next] < math.Max(2.5, .45*float64(informative)) {
		return "unknown"
	}
	return languageCodes[best]
}
