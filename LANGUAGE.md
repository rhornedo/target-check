# Which lines still sound like the original?

Suppose you receive a Spanish subtitle track. One cue still says “I can barely see the road.” Setting the expected language to Spanish gives the reviewer a reason to check that line. A cue that says “Sorry!” is too short for this model to classify. Both need a human decision.

The [review engine](engine/review.go) flags a language mismatch only when the reviewer chooses a language and [the classifier](engine/language.go) returns a different one. When a reference track is available, a separate rule can flag verbatim copies even where the language check abstains.

## How often does it speak up?

I used 36 sets of original dialogue in English, Spanish and French, then tested 12 more sets of signs, titles and short instructions. The [test file](engine/language_test.go) keeps all three variants together. The examples are synthetic and share 48 underlying meanings. None of these strings appears verbatim in the training set.

| Text | Language | Identified correctly | Wrong language | Abstained |
| --- | --- | ---: | ---: | ---: |
| Dialogue | English | 32 | 0 | 4 |
| Dialogue | Spanish | 20 | 0 | 16 |
| Dialogue | French | 28 | 0 | 8 |
| Signs and fragments | English | 3 | 0 | 9 |
| Signs and fragments | Spanish | 0 | 0 | 12 |
| Signs and fragments | French | 3 | 0 | 9 |

The model made a decision on **80 of 108 dialogue cues** (74%) and **6 of 36 fragments** (17%). For example, if the English lines were accidentally left in a Spanish track, the language check alone would flag 32 of the 36 dialogue cues. Reversing the direction gives just 20 of 36. The score depends on the language of the leftover text.

The model missed every Spanish fragment. Check titles, signs, names and short replies manually even when the language queue is empty. The zero wrong labels here apply to this small set alone. Real footage, regional speech, code-switching, loanwords and languages outside the three candidates can all produce false flags. A correct language label says nothing about the accuracy of the translation.

## What runs on the device

The Go binary includes [60 original conversational sentences per language](engine/training). Both the native tool and the WebAssembly build estimate a character trigram distribution for each language once at startup. The model never trains on the user's captions.

1. Split text into words, excluding formatting and bracketed sound cues. Retain accents and mark word boundaries. For example, the word “cat” contributes the patterns `_ca`, `cat` and `at_`.
2. Estimate each pattern's probability from its language-specific count, with 0.5 added to every observed vocabulary entry in each language.
3. Sum log probabilities for known patterns within each distinct word and divide by the word's length. This limits the influence of a long technical term. Skip most capitalized words after the first token in mixed-case text to reduce the effect of names.
4. Require ten retained letters, three distinct words with evidence and at least 40% recognized patterns. The best score must exceed the runner-up by at least 2.5 log units or 0.45 times the number of informative words, whichever is greater. Otherwise return `unknown`.

These cutoffs are editorial choices. The score margin has no calibrated probability interpretation.

## Repeat the check

From the repository root, run the following with Go 1.25 or newer.

```sh
go test -v -run TestLanguage ./engine
go test -bench BenchmarkLanguage5000 -benchmem -run '^$' ./engine
```

The benchmark cycles through the 108 dialogue cues until it reaches 5,000 classifications. An example native run on an Apple M3 Pro with Go 1.26.12 took about 7 ms per batch. Parsing, alignment, browser rendering and startup are outside that measurement.
