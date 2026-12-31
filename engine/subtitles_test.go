package engine

import (
	"slices"
	"strings"
	"testing"
)

func TestTrackFormats(t *testing.T) {
	srt := "\ufeff10\r\n00:00:00,123 --> 00:00:03,400\r\n  <i>¿Todo bien?</i>\r\nOui ! 👋 \r\n  \r\n\r\n00:00:02.890 --> 01:02:03.004\r\n42"
	vtt := "WEBVTT sample\n\nopening\n00:00.123 --> 00:03.400\n  <i>¿Todo bien?</i>\nOui ! 👋 \n\n00:02.890 --> 01:02:03.004\n42\n"
	want := []Cue{
		{Start: 123, End: 3400, Text: "  <i>¿Todo bien?</i>\nOui ! 👋 "},
		{Start: 2890, End: 3723004, Text: "42"},
	}
	for _, raw := range []string{srt, vtt, strings.ReplaceAll(vtt, "\n", "\r")} {
		got, err := Parse(raw)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("unexpected parse %+v with error %v", got, err)
		}
	}
}

func TestTrackExports(t *testing.T) {
	cues := []Cue{
		{Start: 0, End: 1, Text: "<b><i>💡</i>\nYes!</b>"},
		{Start: 0, End: 359999999, Text: "<u>Test</u> &lt; 3"},
	}
	for format, want := range map[string]string{
		"srt": "1\n00:00:00,000 --> 00:00:00,001\n<b><i>💡</i>\nYes!</b>\n\n2\n00:00:00,000 --> 99:59:59,999\n<u>Test</u> &lt; 3\n\n",
		"vtt": "WEBVTT\n\n00:00:00.000 --> 00:00:00.001\n<b><i>💡</i>\nYes!</b>\n\n00:00:00.000 --> 99:59:59.999\n<u>Test</u> &lt; 3\n\n",
	} {
		got, err := Encode(cues, format)
		if err != nil || got != want {
			t.Errorf("unexpected %s export %q with error %v", format, got, err)
		}
		again, err := Parse(got)
		if err != nil || !slices.Equal(again, cues) {
			t.Errorf("%s failed round trip: %+v with error %v", format, again, err)
		}
	}
	if data, err := Encode(cues, "txt"); err == nil || data != "" {
		t.Error("unknown format was accepted")
	}
}

func TestTrackRejectsMalformedFilesAtomically(t *testing.T) {
	const first = "1\n00:00:01,000 --> 00:00:02,000\nOne.\n\n"
	const second = "00:00:03,000 --> 00:00:04,000\nTwo."
	const header = "WEBVTT\n\n"
	for name, pair := range map[string][2]string{
		"no text":              {" \n\n", "no subtitles"},
		"header only":          {header, "no subtitles"},
		"UTF16":                {"1\x00\n\x00", "UTF-8"},
		"non UTF8":             {first + "\xff", "UTF-8"},
		"missing timing":       {first + "2", "line 5"},
		"bad ID":               {first + "two\n" + second, "line 5"},
		"bad separator":        {first + "2\n00:00:04,000 -> 00:00:04,500\nText", "line 6"},
		"no gap":               {strings.TrimSuffix(first, "\n") + "2\n" + second, "missing blank line"},
		"blank caption":        {first + "2\n00:00:03,000 --> 00:00:04,000\n \n", "cue 2"},
		"reversed timestamps":  {first + "00:00:04,000 --> 00:00:03,100\nx", "cue 2"},
		"out of order":         {first + "00:00:00,999 --> 00:00:04,100\nx", "previous cue"},
		"bad minutes":          {first + "00:60:00,000 --> 01:00:01,000\nx", "timestamp"},
		"bad seconds":          {first + "00:00:60,000 --> 00:01:01,000\nx", "timestamp"},
		"precision":            {first + "00:00:03,0000 --> 00:00:04,000\nx", "timestamp"},
		"unsupported metadata": {"WEBVTT\nX-TIMESTAMP-MAP=0\n\n", "metadata"},
		"note":                 {header + "NOTE translator\nnotes", "notes"},
		"style":                {header + "STYLE\n::cue {color:red}", "styles"},
		"region":               {header + "REGION\nid:test", "regions"},
		"cue position":         {header + "01:33.333 --> 01:34.200 line:10%\nx", "settings"},
		"wrong VTT clock":      {header + second, "timestamp"},
		"unknown SRT fields":   {first + "00:00:03,000 --> 00:00:04,000 X1:24\nx", "positioning"},
		"malformed header":     {"WEBVTT 00:00.000 --> 00:03.000\ntest", "line 1"},
		"overlong input":       {strings.Repeat(" ", maxTrackBytes+1), "2 MiB"},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := Parse(pair[0])
			if out != nil || err == nil || !strings.Contains(err.Error(), pair[1]) {
				t.Errorf("expected no cues and error including %q, got %v, %v", pair[1], out, err)
			}
		})
	}
}

func TestTrackRejectedEditsCannotBeExported(t *testing.T) {
	bad := [][]Cue{
		nil, {{Start: -1, End: 10, Text: "A"}}, {{Start: 5, End: 5, Text: "A"}},
		{{Start: 0, End: maxTrackTime, Text: "A"}},
		{{Start: 24, End: 420, Text: "A"}, {Start: 23, End: 43, Text: "B"}},
	}
	for _, text := range []string{"", " \t ", "\nHello", "Hi\n", "1\n \n2", "Hey\rbye", "\x00", "\xff", "\u200B",
		"one\n00:10.001 --> 00:12.008\ntwo", "<script>Hi</script>", "<i> </i>", "<i>x", "</b>", "<b><u>x</b></u>",
		"{\\an8}Test", "<v Pedro>hello", "<00:05.000>Hi", "<", "</", "X\u2028Y", "<img src=x>", "<b class='x'>Bold</b>"} {
		bad = append(bad, []Cue{{Start: 0, End: 1000, Text: text}})
	}
	for _, cs := range bad {
		if Validate(cs) == nil {
			t.Errorf("validation accepted %v", cs)
		}
		for _, format := range []string{"srt", "vtt"} {
			if out, err := Encode(cs, format); err == nil || out != "" {
				t.Errorf("%s exported invalid cues %v", format, cs)
			}
		}
	}
}

func TestTrackBounds(t *testing.T) {
	const block = "00:00:00,000 --> 00:00:01,000\nA\n\n"
	cues, err := Parse(strings.Repeat(block, maxTrackCues))
	if err != nil || len(cues) != maxTrackCues {
		t.Fatalf("valid size: %v", err)
	}
	if Validate(append(cues, cues[0])) == nil {
		t.Error("accepted an oversized cue list")
	}
	if _, err := Parse(strings.Repeat(block, maxTrackCues+1)); err == nil {
		t.Error("accepted an oversized file")
	}
	excess := []Cue{{Start: 0, End: 1000, Text: strings.Repeat("💡", maxTrackBytes/4)}, {Start: 1000, End: 2000, Text: "!"}}
	if Validate(excess) == nil {
		t.Error("validation counted characters instead of UTF-8 bytes")
	}
	const prefix = "00:00:00,000 --> 00:00:01,000\n"
	big, err := Parse(prefix + strings.Repeat("x", maxTrackBytes-len(prefix)))
	if err != nil {
		t.Fatal(err)
	}
	if text, err := Encode(big, "srt"); text != "" || err == nil {
		t.Error("oversized formatted export should fail")
	}
}

func FuzzTrackReencode(f *testing.F) {
	f.Add("WEBVTT\n\n00:03.001 --> 00:04.000\nHi")
	f.Add("00:01:02,003 --> 00:01:03,004\nReady?\n")
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 65536 {
			t.Skip()
		}
		cues, err := Parse(raw)
		if err != nil {
			return
		}
		for _, format := range []string{"srt", "vtt"} {
			result, err := Encode(cues, format)
			if err != nil {
				t.Fatal(err)
			}
			reparsed, err := Parse(result)
			if err != nil || !slices.Equal(reparsed, cues) {
				t.Fatalf("unstable %s roundtrip: %q with %v", format, result, err)
			}
		}
	})
}
