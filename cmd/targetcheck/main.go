// Command targetcheck runs the same review as the browser in a batch or CI job.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/rhornedo/target-check/engine"
	"io"
	"os"
)

type item struct {
	Path   string         `json:"path"`
	Count  int            `json:"cueCount"`
	Review *engine.Review `json:"review,omitempty"`
	Error  string         `json:"error,omitempty"`
}

func read(path string) ([]engine.Cue, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	if err != nil {
		return nil, err
	}
	return engine.Parse(string(raw))
}
func run(args []string, out, log io.Writer) int {
	var opts engine.Options
	flags := flag.NewFlagSet("targetcheck", flag.ContinueOnError)
	flags.SetOutput(log)
	src := flags.String("source", "", "Optional reference SRT or VTT for the same recording")
	gate := flags.Bool("fail", false, "Exit 1 on any review flags")
	flags.StringVar(&opts.Language, "lang", "", "Expected language en, es, fr (off by default)")
	flags.IntVar(&opts.CPS, "cps", 20, "Maximum characters per second")
	flags.IntVar(&opts.Width, "width", 42, "Maximum characters on a line")
	flags.Usage = func() {
		fmt.Fprintln(log, "Usage: targetcheck [options] captions.srt [other.vtt ...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() < 1 {
		flags.Usage()
		return 2
	}
	var source []engine.Cue
	if *src != "" {
		var err error
		source, err = read(*src)
		if err != nil {
			fmt.Fprintln(log, "Reference:", err)
			return 2
		}
	}
	status := 0
	enc := json.NewEncoder(out)
	for _, name := range flags.Args() {
		result := item{Path: name}
		cues, err := read(name)
		if err == nil {
			result.Count = len(cues)
			var r engine.Review
			r, err = engine.Check(source, cues, opts)
			if err == nil {
				result.Review = &r
				if *gate && len(r.Issues) > 0 {
					status = max(status, 1)
				}
			}
		}
		if err != nil {
			result.Error = err.Error()
			status = 2
		}
		if err := enc.Encode(result); err != nil {
			fmt.Fprintln(log, err)
			return 2
		}
	}
	return status
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
