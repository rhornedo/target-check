# Draft captions from a transcript

Paste the words you want on screen. Put a speaker change or a deliberate cut on a new line. Set the clip length if you know it. Without a clip length, the browser estimates a reading pace of 16 characters per second.

Review the times against your recording before publishing. The draft starts at zero and fills the timeline continuously. It cannot hear the speaker, find silences or tell when the picture changes.

## How the words fit

Each nonempty input line starts a fresh cue. Spaces and tabs between words collapse to a single space. A nonbreaking space stays with its neighbours, including the narrow space before French punctuation. The text is literal. Characters that could start a subtitle tag or a timing arrow are escaped for export.

A long paragraph often admits several ways to wrap the same words. For instance, at 27 characters per line, the first line could include the word “Then”. Keeping the sentences together gives a cleaner break.

```text
First, wait a minute.
Then catch the train.
```

The [line planner](engine/draft.go) works backwards through the paragraph. At each word it compares a one-line caption with a first line followed by a second. It caches the best remaining layout in both cases. This lets it consider the next caption as well as the current one, without enumerating every possible layout.

The score favours punctuation, fewer unnecessary cuts and lines of similar length. These are editorial preferences. The limit is two lines per cue. A word wider than the chosen limit stays intact on its own line and triggers a width warning. Character counts use Unicode code points, so a combined accent or an emoji sequence can take more than one count.

## How the time fits

- Automatic timing estimates the milliseconds needed to read the visible characters at the selected speed, rounded up. Each caption gets at least one second.
- A longer clip distributes the available time in proportion to those estimates.
- A shorter clip keeps one second per caption where possible and shares the rest according to additional reading time. If even that minimum cannot fit, each cue gets at least one millisecond and the remaining time follows the original proportions. Check the speed warnings and consider shortening the text.
- Boundaries are calculated from cumulative time. Each start equals the preceding end, and the final end matches the chosen clip length exactly.

The browser drafts at 36 characters per line and 16 per second. The Go function defaults to 42 and 20 if no limits are supplied. The supported ranges are 10–100 and 5–80 respectively. Drafts accept up to 100,000 bytes of UTF-8 plain text and 5,000 cues. A specified clip must be shorter than 100 hours and long enough for at least one millisecond per cue.

See the [timing and layout tests](engine/draft_test.go) and [subtitle file guide](FORMATS.md).
