# Subtitle file guide

Use a plain UTF-8 subtitle file with at most 5,000 captions and 2 MiB (2,097,152 bytes) per track. Keep your original if you need cue IDs, headers, styling or placement. Export writes a fresh file with the edited text and times.

## SRT

```text
1
00:00:01,500 --> 00:00:04,250
The last ferry leaves at 8.
Meet me at the dock.

2
00:00:05,000 --> 00:00:07,125
I'll bring the bikes.
```

Numeric cue IDs are optional. Each timestamp needs two digits for hours, minutes and seconds, followed by three digits for milliseconds. The reader also accepts a period as the decimal separator. Export uses a comma and numbers cues from 1 in file order.

## WebVTT

```text
WEBVTT

pier
00:01.500 --> 00:04.250
El último ferry sale a las 8.
Nos vemos en el muelle.

00:00:05.000 --> 00:00:07.125
Yo llevo las bicis.
```

Start with `WEBVTT` followed by a blank line. A short description on the header line and an identifier above a cue are accepted and omitted from the exported file. Timestamps can omit the hours and must use a period. Export includes the hours. The reader rejects note blocks, styles, regions, timestamp maps and positioning settings. Use the plain-caption export in your editor for these files.

## Rules for both formats

- Times refer to the start of the recording. Each caption must end after it starts and before 100 hours. Start times must stay in order. Concurrent speakers can have overlapping cues.
- A blank or whitespace-only line separates captions. Each cue needs visible text. The sequence `-->` is reserved for timing lines. A missing separator will trigger an error at the cue containing the extra timing line.
- Lowercase `<b>`, `<i>` and `<u>` tags must nest correctly and close within the same caption. They are preserved literally on export. Use `&lt;` to represent a literal less-than sign. Other markup and ASS override tags are unsupported.
- An optional leading UTF-8 byte order mark is removed. Windows, Unix and classic Mac line endings are accepted. Export uses LF and keeps spaces and line breaks inside captions.
- File limits apply after formatting too. Adding numbers or full timestamps to a file close to the limit can push it over 2 MiB. Split a long track if export reports a size error.
- Parsing stops at the first error without returning a partial track. Cue numbers in errors count captions from 1, regardless of the identifiers in the file.

The [parser and writer](engine/subtitles.go) and their [round-trip tests](engine/subtitles_test.go) define the supported subset.
