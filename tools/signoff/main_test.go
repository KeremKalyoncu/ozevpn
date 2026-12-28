package main

import (
	"os/exec"
	"testing"
)

func TestSignedOff(t *testing.T) {
	cases := []struct {
		name    string
		signoff string
		want    bool
	}{
		{"same person", "Ada Lovelace <ada@example.com>", true},
		{"same email, other name", "ada <ADA@example.com>", true},
		{"same name, other email", "Ada Lovelace <support@example.com>", true},
		{"someone else", "Bob <bob@example.com>", false},
		{"no email", "Ada Lovelace", false},
		{"broken email", "Ada Lovelace <ada>", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		c := commit{name: "Ada Lovelace", email: "ada@example.com", signoffs: []string{tc.signoff}}
		if got := c.signedOff(); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestParseLogRejectsBrokenRecord(t *testing.T) {
	if _, err := parseLog("abc\x1fsubject\x1e"); err == nil {
		t.Fatal("a record with missing fields must fail, not pass silently")
	}
}

func TestCheckReadsRealCommits(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		// An empty hooks path keeps the developer's own hooks out of the scratch repository.
		base := []string{"-c", "core.hooksPath=" + t.TempDir(), "-c", "commit.gpgsign=false",
			"-c", "user.name=Ada", "-c", "user.email=ada@example.com"}
		cmd := exec.Command("git", append(base, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("commit", "-q", "--allow-empty", "-m", "old commit")
	git("tag", "base")
	git("switch", "-q", "-c", "work")
	git("commit", "-q", "--allow-empty", "-s", "-m", "signed", "-m", "Body text.")
	git("switch", "-q", "main")
	git("commit", "-q", "--allow-empty", "-s", "-m", "signed on main")
	git("merge", "-q", "--no-ff", "-m", "Merge work", "work")

	total, missing, err := check(dir, "base..HEAD")
	if err != nil || total != 2 || len(missing) != 0 {
		t.Fatalf("signed range: total=%d missing=%v err=%v", total, missing, err)
	}

	git("commit", "-q", "--allow-empty", "-m", "unsigned", "-m", "Mentions Signed-off-by: Ada <ada@example.com> in the text.\n\nMore text.")
	_, missing, err = check(dir, "base..HEAD")
	if err != nil || len(missing) != 1 || missing[0].subject != "unsigned" {
		t.Fatalf("unsigned commit not reported: missing=%v err=%v", missing, err)
	}

	if _, _, err = check(dir, "nosuchref..HEAD"); err == nil {
		t.Fatal("an unknown range must fail")
	}
}
