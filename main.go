package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var version = "dev"

var headerStyle = lipgloss.NewStyle().Bold(true)

func main() {
	yes := flag.Bool("y", false, "update all clean repos without prompting")
	flag.BoolVar(yes, "all", false, "update all clean repos without prompting")
	showVersion := flag.Bool("version", false, "print version")
	flag.Usage = usage
	flag.Parse()

	if *showVersion {
		fmt.Println("gclean " + version)
		return
	}

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		fatal(err)
	}

	fmt.Println(headerStyle.Render("▌gclean · " + abs))
	fmt.Println()

	if isWorkTree(abs) {
		singleRepo(abs)
		return
	}

	repos, err := scanDir(abs, max(2, runtime.NumCPU()-1))
	if err != nil {
		fatal(err)
	}
	if len(repos) == 0 {
		fmt.Println("No git repos found in " + abs)
		return
	}

	var clean []Repo
	for _, r := range repos {
		if r.OffDefault() || r.Dirty {
			fmt.Println(listingLine(r))
		}
		if !r.Dirty {
			clean = append(clean, r)
		}
	}
	if len(clean) == 0 {
		fmt.Println("\nNo clean repos to update.")
		return
	}

	chosen := clean
	if !*yes {
		if !stdoutIsTTY() {
			fmt.Println("\nNot a terminal — rerun with -y to update all clean repos.")
			return
		}
		fmt.Println()
		final, err := tea.NewProgram(newSelector(clean)).Run()
		if err != nil {
			fatal(err)
		}
		chosen = final.(selectorModel).chosen()
	}
	if len(chosen) == 0 {
		return
	}

	fmt.Println()
	runUpdater(chosen)
}

func singleRepo(dir string) {
	root, err := workTreeRoot(dir)
	if err != nil {
		fatal(fmt.Errorf("not a git repo: %s", root))
	}
	r := scanRepo(root)
	if r.Dirty {
		fmt.Println(listingLine(r) + " — leaving it alone")
		os.Exit(1)
	}
	runUpdater([]Repo{r})
}

func runUpdater(repos []Repo) {
	if !stdoutIsTTY() {
		if !plainUpdate(repos) {
			os.Exit(1)
		}
		return
	}
	final, err := tea.NewProgram(newUpdater(repos)).Run()
	if err != nil {
		fatal(err)
	}
	if final.(updaterModel).failed() {
		os.Exit(1)
	}
}

func stdoutIsTTY() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func listingLine(r Repo) string {
	state := okStyle.Render("clean")
	if r.Dirty {
		state = errStyle.Render("dirty")
	}
	line := fmt.Sprintf("%s  %-35s %s", state, r.Name, r.Branch)
	if r.Behind > 0 {
		line += behindStyle.Render(fmt.Sprintf(" ↓%d", r.Behind))
	}
	return line
}

func usage() {
	fmt.Fprint(os.Stderr, `gclean — reset clean git repos to their default branch

Scans a directory of git repos, shows which ones are off master/main or
dirty, then lets you pick the clean ones to fetch + checkout + pull, all
in parallel. Run inside a single repo to update just that one.

Usage:
  gclean [flags] [dir]

Flags:
  -y, --all      update all clean repos without prompting
      --version  print version
  -h, --help     show this help

Exit codes:
  0  everything updated (or nothing to do)
  1  a repo failed to update, or the single target repo is dirty
`)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "gclean: "+err.Error())
	os.Exit(1)
}
