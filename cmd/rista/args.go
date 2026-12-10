package main

import (
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/naki0227/rista/internal/lexicon"
)

const usage = `usage: rista run|check|fmt|cpp [-pack ID] FILE
       rista fmt [-pack ID] -to ID FILE
       rista fmt -linear FILE.ristc
       rista packs
       rista version
FILE may be - for standard input. -pack names the language pack FILE is
written in (default latin); fmt -to rewrites it in another pack. rista packs
lists the packs; rista version prints the version of this build.
A FILE ending in .ristc is a magic-circle file (ADR 0017): it is read in the
pack it names, and -pack, if given, must be that pack. fmt writes it in the
canonical form; fmt -linear prints the linear program it reads as.`

// command is one parsed command line.
type command struct {
	name     string
	path     string
	pack, to *lexicon.Pack // to is nil unless fmt -to was given
	packSet  bool          // -pack was given
	linear   bool          // fmt -linear (magic-circle files only)
}

// parseArgs reads the command line. On a usage error it writes the reason
// and the usage to stderr and returns ok false; the exit status is then 2.
func parseArgs(args []string, stderr io.Writer) (c command, ok bool) {
	fail := func(format string, a ...any) (command, bool) {
		if format != "" {
			fmt.Fprintf(stderr, "rista: "+format+"\n", a...)
		}
		fmt.Fprintln(stderr, usage)
		return command{}, false
	}
	if len(args) == 0 {
		return fail("")
	}
	c.name = args[0]
	switch c.name {
	case "packs", "version":
		if len(args) != 1 {
			return fail("%s takes no arguments", c.name)
		}
		return c, true
	case "run", "check", "fmt", "cpp":
	default:
		return fail("")
	}
	fs := flag.NewFlagSet(c.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	packID := fs.String("pack", lexicon.Latin().ID, "")
	toID := fs.String("to", "", "")
	linear := fs.Bool("linear", false, "")
	if err := fs.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return fail("")
		}
		return fail("%v", err)
	}
	if fs.NArg() != 1 {
		return fail("")
	}
	c.path = fs.Arg(0)
	var msg string
	if c.pack, msg = pack(*packID); msg != "" {
		return fail("%s", msg)
	}
	set := false
	fs.Visit(func(f *flag.Flag) {
		set = set || f.Name == "to"
		c.packSet = c.packSet || f.Name == "pack"
	})
	if *linear {
		if c.name != "fmt" || !isCircle(c.path) {
			return fail("-linear is only for fmt of a magic-circle file (.ristc)")
		}
		c.linear = true
	}
	if set && isCircle(c.path) {
		return fail("-to is not for magic-circle files; fmt -linear prints the program, which fmt -to can convert")
	}
	if set {
		if c.name != "fmt" {
			return fail("-to is only for fmt")
		}
		if c.to, msg = pack(*toID); msg != "" {
			return fail("%s", msg)
		}
	}
	return c, true
}

// pack returns the pack with the given ID, or a message that lists the
// packs there are.
func pack(id string) (*lexicon.Pack, string) {
	if p, ok := lexicon.Get(id); ok {
		return p, ""
	}
	ids := make([]string, 0, 2)
	for _, p := range lexicon.All() {
		ids = append(ids, p.ID)
	}
	return nil, fmt.Sprintf("unknown pack %q; the packs are %s (see rista packs)", id, strings.Join(ids, ", "))
}

// listPacks writes one line per pack: its ID, its script and whether its
// spellings are adopted (stable) or candidates (draft, 試案).
func listPacks(w io.Writer) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSCRIPT\tSTATUS")
	for _, p := range lexicon.All() {
		status := "stable"
		if p.Draft {
			status = "draft (試案)"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", p.ID, p.Script, status)
	}
	tw.Flush()
}
