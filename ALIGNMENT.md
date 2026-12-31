# How many missing lines are really timing problems?

One speaker says “Platform 12, in five minutes.” The translation uses two consecutive captions. A one-to-one matcher might leave the second caption unpaired and report a changed number in the first. Target Check can group the two captions before it compares any numbers.

The opposite error is possible too. If the translation is a second late, a neighbouring caption can look like a convincing match. Always inspect the timings of a few known lines before relying on the review queue.

## Reproduce the experiment

From the repository root, run these commands with Go 1.26.12. The [generator, baselines and scoring rules](engine/align_test.go) use the standard library and a fixed seed of 2718.

```sh
go test ./engine -run '^TestSyntheticTimingStudy$' -count=1 -v
go test ./engine -run '^Test(Align|Shift)' -count=1
go test ./engine -run '^$' -bench '^BenchmarkAlign5000$' -benchmem
```

Each condition uses the same 100 **synthetic** track pairs, with 60 time spans per pair. A span lasts 1,500–4,699 ms. The next one starts 150–1,399 ms after it. The generator assigns a 3% chance of omission on each side and a 7% chance of a split into two or three cues on each side. The remaining 80% are one-to-one. Within a span, pieces are equally spaced with a 40 ms gap. The translation gets one random timing adjustment per span, plus a fixed delay in the last experiment.

The generated answer key has 5,643 shared groups and 357 genuine gaps. A correct match has to recover **all** cue indices on both sides of a group. Precision divides that count by the number of proposed matches. Recall divides it by 5,643. A false gap is an unpaired cue that belonged to a shared group. The table pools counts across the 100 pairs in each condition.

| Translation timing | Method | Exact matches | Precision | Recall | False gaps |
| --- | --- | ---: | ---: | ---: | ---: |
| ±60 ms | Greedy one-to-one | 4,800 | 91.83% | 85.06% | 2,091 |
| ±60 ms | Grouped | 5,643 | 100.00% | 100.00% | 0 |
| ±450 ms | Greedy one-to-one | 4,800 | 91.83% | 85.06% | 2,091 |
| ±450 ms | Grouped | 5,562 | 98.56% | 98.56% | 81 |
| 1,250 ms late ±60 ms | Greedy one-to-one | 3,187 | 87.10% | 56.48% | 5,234 |
| 1,250 ms late ±60 ms | Grouped | 3,084 | 78.45% | 54.65% | 4,294 |
| 1,250 ms late ±60 ms | Grouped after accepting suggestions | 4,680 | 92.44% | 82.93% | 1,576 |

The greedy baseline takes the highest-scoring remaining single overlap for each reference cue in order. It uses the same timing thresholds as the grouped method. It cannot recover a split exactly. With a fixed delay and no correction, greedy actually recovered **103 more** exact groups than grouping did. The extra flexibility can make a bad timing match look better.

The engine suggested a correction on 65 of the 100 delayed pairs. All 65 were within 30 ms of the known correction of −1,250 ms. The last row accepts each offered correction and leaves the other 35 tracks untouched. Neither zero-delay condition triggered a suggestion.

## What the engine does

[Align](engine/align.go) scores single matches, splits and joins of up to three contiguous cues by intersection over union of active milliseconds. Silence inside a group adds no overlap. To admit a candidate, the shared time must cover at least 40% of the longer side and 50% of the shorter. Each piece of a split must also contribute at least 60% of its own duration. Substantial overlap between pieces rules out a split. Each extra piece costs 0.04 points.

A dynamic program finds the highest-scoring sequence of candidates that preserves order and uses each cue at most once. A Fenwick tree stores the best path up to each translation position. A path becomes eligible for extension only after its final reference cue. This avoids allocating a full reference-by-translation matrix. A reference cue overlapping more than 64 translation cues cannot start a match. Unused cues appear as individual gaps.

[SuggestShift](engine/align.go) searches ±120 seconds in 50 ms bins. Similar-duration cue pairs vote for the difference between their midpoints. The strongest peak must stand clear of rivals at least 300 ms away. A second pass requires both edges to match within 160 ms at four or more distinct anchors covering at least 70% of the larger track. Early and late anchors must corroborate the correction. Large changes in the median offset across the track, offsets under 150 ms, and invalid resulting timestamps suppress the suggestion. The signed correction applies to the translation only, subject to user approval.

## Limits

This is a controlled timing test. It does not estimate performance on professionally translated films, speech recognition output or live captions. The generator favours the supported group sizes, keeps the same order and shifts both ends of each span equally. It has no semantic labels. Real edits, missing scenes, changed playback speeds, simultaneous speakers and independently rewritten lines need manual review. A matched timestamp says nothing about the accuracy of the translation.
