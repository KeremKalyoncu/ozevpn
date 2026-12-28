// Command signoff fails when a commit in a range lacks the author's Signed-off-by line, the
// Developer Certificate of Origin statement (https://developercertificate.org/).
//
//	go run ./tools/signoff <base>..<head>
package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

const (
	fieldSep  = "\x1f"
	recordSep = "\x1e"
	valueSep  = "\x1d"
	// Merge commits are skipped: GitHub writes them and cannot sign them off.
	logFormat = "--format=%H%x1f%s%x1f%an%x1f%ae%x1f%(trailers:key=Signed-off-by,valueonly,unfold,separator=%x1d)%x1e"
)

type commit struct {
	hash, subject, name, email string
	signoffs                   []string
}

func parseLog(out string) ([]commit, error) {
	var commits []commit
	for _, rec := range strings.Split(out, recordSep) {
		rec = strings.TrimSpace(rec)
		if rec == "" {
			continue
		}
		f := strings.Split(rec, fieldSep)
		if len(f) != 5 {
			return nil, fmt.Errorf("unexpected git log record: %q", rec)
		}
		commits = append(commits, commit{f[0], f[1], f[2], f[3], strings.Split(f[4], valueSep)})
	}
	return commits, nil
}

// signedOff accepts a matching name or a matching email: Dependabot signs off with another address
// than the one it commits with.
func (c commit) signedOff() bool {
	for _, s := range c.signoffs {
		name, rest, ok := strings.Cut(s, "<")
		email, _, closed := strings.Cut(rest, ">")
		name, email = strings.TrimSpace(name), strings.TrimSpace(email)
		if !ok || !closed || name == "" || !strings.Contains(email, "@") {
			continue
		}
		if strings.EqualFold(name, c.name) || strings.EqualFold(email, c.email) {
			return true
		}
	}
	return false
}

func check(dir, revRange string) (total int, missing []commit, err error) {
	cmd := exec.Command("git", "log", "--no-merges", logFormat, "--end-of-options", revRange, "--")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return 0, nil, fmt.Errorf("git log %s: %w", revRange, err)
	}
	commits, err := parseLog(string(out))
	if err != nil {
		return 0, nil, err
	}
	for _, c := range commits {
		if !c.signedOff() {
			missing = append(missing, c)
		}
	}
	return len(commits), missing, nil
}

func main() {
	if len(os.Args) != 2 || !strings.Contains(os.Args[1], "..") {
		fmt.Fprintln(os.Stderr, "usage: signoff <base>..<head>")
		os.Exit(2)
	}
	total, missing, err := check(".", os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if len(missing) == 0 {
		fmt.Printf("%d commit: Signed-off-by tamam / all signed off\n", total)
		return
	}
	fmt.Fprintln(os.Stderr, "Signed-off-by satırı eksik ya da yazarla eşleşmiyor / missing or not the author's:")
	for _, c := range missing {
		fmt.Fprintf(os.Stderr, "  %.10s %s\n", c.hash, c.subject)
	}
	fmt.Fprintln(os.Stderr, "Düzeltmek için / to fix: git rebase --signoff origin/main (CONTRIBUTING.md)")
	os.Exit(1)
}
