# Target Check

[Make captions from text](https://rhornedo.github.io/target-check/) · [Try the ferry scene](https://rhornedo.github.io/target-check/#demo) · [Run the checks in a terminal](#batch-review)

Paste a script. Add a video length in seconds or leave it blank. The editor splits the words into short captions and gives each one a place on the timeline. No account, file or API key is required.

Use **Tap along** while you read aloud or play a local video to replace the estimated timing. Then export a subtitle track for an editor, plain text to share, or a silent animated GIF. The GIF uses a choice of three illustrated backgrounds and supports tracks up to 60 seconds with up to 100 captions. It runs at 640 × 360 with boundaries rounded to 10 ms. A player may change the playback speed of very short frames. To put subtitles on footage, bring the SRT or WebVTT into your video editor. Target Check does not transcribe audio or encode a new video.

## Review a translation

In [The last crossing](https://rhornedo.github.io/target-check/#demo), a family has 15 minutes to catch the ferry. The Spanish captions give them 50. Fix that line and follow **Next flag** to an English sentence left in the Spanish track. A later line disappears entirely. The story and mistakes are fictional. Both [English](examples/crossing.en.srt) and [Spanish](examples/crossing.es.srt) tracks are here for testing.

1. Open the track you want to change. One file is enough to check reading speed, lengths and overlaps.
2. Add an optional reference for the same recording to find unpaired cues or changes to written digits. If a time shift is suggested, check it against the recording before you apply it.
3. Choose English, French or Spanish as the expected language to flag unexpected language switches. Check the results manually. The model abstains on uncertain lines. It cannot assess translation quality.
4. Edit a cue, insert a missing line, or mark a deliberate difference reviewed. The review CSV includes times, cue numbers and reasons. Download your work before closing the page. Changes live in this tab only.

[Format guide](FORMATS.md) · [Draft timing](DRAFT.md) · [Alignment study](ALIGNMENT.md) · [Language evaluation](LANGUAGE.md)

## How the checks work

- Go runs the same review in a native command and in WebAssembly. React handles playback and editing. A Web Worker processes the text, so the interface stays available. Static files are served from GitHub Pages. Video playback uses a local object URL. No media, caption text or analytics are sent back by the app.
- The [line planner](engine/draft.go) uses dynamic programming to balance line lengths against breaks at punctuation. The browser drafts at 36 characters per line and 16 per second. Existing files start at 42 and 20. The targets are adjustable. Newlines in the input force new captions. Automatic timing is an estimate from text length.
- The [timing matcher](engine/align.go) groups up to three consecutive captions on either side of a single caption. Across 100 synthetic track pairs with up to 450 ms of timing jitter, grouping cut false gaps from 2,091 to 81. A constant delay caused a different failure. Without correction, grouping recovered fewer exact matches than a simpler baseline. [Read the full comparison](ALIGNMENT.md).
- A local [character trigram model](engine/language.go) was trained on 180 original sentences. It identified 80 of 108 synthetic dialogue cues correctly, skipping 28. It skipped 30 of 36 short fragments. These are small controlled tests. Model outputs are cues for a human reviewer.
- Numeric checks compare repeated digit strings across a matched group, preserving signs and percentages while tolerating decimal comma and point substitutions. Check units, thousands separators, dates, spoken numbers and context yourself. Equivalent wording and translated idioms can still be flagged.

## Batch review

Go 1.25 or newer. The command has no third-party Go dependencies. It emits one JSON record per file. Indices inside links and issues start at zero. The editor and human-readable messages use one-based cue numbers.

```sh
go test ./...
go run ./cmd/targetcheck -lang es -source examples/crossing.en.srt examples/crossing.es.srt
go build -o build/targetcheck ./cmd/targetcheck
./build/targetcheck -cps 20 -width 42 -fail examples/*.srt
```

The final example deliberately exits 1 because the Spanish file contains review flags. Without `-fail`, a successful check exits 0 even when there are findings. Invalid input or an unreadable file exits 2. A malformed track in a batch does not stop the next track from being checked.

## Build the site

Tested with Go 1.26.12, Node 24 and pnpm 11. The [build](web/build.mjs) uses the matching Go runtime, compresses the WebAssembly module and bundles local fonts, icons and scripts. The [integration tests](web/check.mjs) exercise that exact worker and compare its output to the native executable.

```sh
pnpm install --frozen-lockfile --ignore-scripts
pnpm build
pnpm test
pnpm preview
```

Open [the preview](http://127.0.0.1:4323/). The deployment directory is `docs/`. Use a recent browser with WebAssembly, workers and gzip decompression. [Third-party licences](docs/licenses.txt) cover the runtime, fonts, React, Lucide and gifenc.

The earlier Chile policy comparison is preserved [online](https://rhornedo.github.io/target-check/policy/) with its [method and Python tests](POLICY.md).
