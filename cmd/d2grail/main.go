package main

import (
	"context"
	"d2grail/internal/config"
	"d2grail/internal/grail"
	"d2grail/internal/tracker"
	"d2grail/internal/watch"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
)

func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "Error:", e)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: d2grail scan FILE.sss | status [-config config.json] | watch [-config config.json]")
	}
	switch args[0] {
	case "scan":
		if len(args) != 2 {
			return fmt.Errorf("usage: d2grail scan FILE.sss")
		}
		s, e := tracker.ReadFile(args[1])
		if e != nil {
			return e
		}
		cat, _ := grail.Load("lod-1.14d")
		out := tracker.Result{Pages: len(s.Pages)}
		for _, p := range s.Pages {
			out.Items = append(out.Items, p.Items...)
		}
		cat.Label(out.Items)
		out.Found = cat.Found(out.Items)
		out.Progress = cat.Progress(out.Found)
		return printJSON(out)
	case "status", "watch":
		fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
		path := fs.String("config", "config.json", "configuration file")
		if e := fs.Parse(args[1:]); e != nil {
			return e
		}
		if fs.NArg() != 0 {
			return fmt.Errorf("unexpected arguments")
		}
		c, e := config.Load(*path)
		if e != nil {
			return e
		}
		scan := func() error {
			r, e := tracker.Scan(c)
			if e != nil {
				return e
			}
			return printJSON(r)
		}
		if args[0] == "status" {
			return scan()
		}
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		return watch.Run(ctx, c, func() error {
			e := scan()
			if e != nil {
				fmt.Fprintln(os.Stderr, "Scan failed; retaining history:", e)
			}
			return e
		})
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
func printJSON(v any) error {
	e := json.NewEncoder(os.Stdout)
	e.SetIndent("", "  ")
	return e.Encode(v)
}
