package main

import (
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const root = "../.."

// The committed graphics must match the generator, so a hand edit or a
// forgotten `go run ./tools/readmeart` fails CI.
func TestCommittedGraphicsAreCurrent(t *testing.T) {
	s, err := loadStats(filepath.Join(root, statsFile))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range render(s) {
		got, err := os.ReadFile(filepath.Join(root, outDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.ReplaceAll(string(got), "\r\n", "\n") != want {
			t.Errorf("%s is stale: run go run ./tools/readmeart", name)
		}
		dec := xml.NewDecoder(strings.NewReader(want))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%s is not valid XML: %v", name, err)
			}
		}
	}
}

func TestEveryReadmeImageExists(t *testing.T) {
	for _, readme := range []string{"README.md", "README.en.md"} {
		raw, err := os.ReadFile(filepath.Join(root, readme))
		if err != nil {
			t.Fatal(err)
		}
		for name := range render(Stats{}) {
			own := strings.Contains(name, "-tr-") == (readme == "README.md")
			if used := strings.Contains(string(raw), outDir+"/"+name); used != own {
				t.Errorf("%s: reference to %s = %v, want %v", readme, name, used, own)
			}
		}
	}
}

func fakeSources(t *testing.T, scorecard string) sources {
	bodies := map[string]string{
		"/best":  `{"badge_percentage_0":100,"badge_percentage_1":65}`,
		"/card":  scorecard,
		"/sonar": `{"component":{"measures":[{"metric":"alert_status","value":"OK"},{"metric":"security_rating","value":"1.0"}]}}`,
		"/reuse": `{"status":"compliant"}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := bodies[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return sources{srv.URL + "/best", srv.URL + "/card", srv.URL + "/sonar", srv.URL + "/reuse"}
}

const card = `{"score":8,"checks":[{"score":10},{"score":-1},{"score":10},{"score":5}]}`

func TestRefreshWritesStatsAndGraphics(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(statsFile)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := run(dir, true, fakeSources(t, card)); err != nil {
		t.Fatal(err)
	}
	got, err := loadStats(filepath.Join(dir, statsFile))
	if err != nil {
		t.Fatal(err)
	}
	want := Stats{time.Now().UTC().Format(time.DateOnly), 100, 65, 8, 2, 4, true, "A", true}
	if got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, outDir, "trust-en-dark.svg")); err != nil {
		t.Fatal(err)
	}
}

// A service outage must not overwrite the board with zeros.
func TestRefreshFailureKeepsOldStats(t *testing.T) {
	missing := fakeSources(t, card)
	missing.reuse += "-gone"
	for name, src := range map[string]sources{"http error": missing, "empty scorecard": fakeSources(t, `{}`)} {
		dir := t.TempDir()
		if err := run(dir, true, src); err == nil {
			t.Errorf("%s: no error", name)
		}
		if _, err := os.Stat(filepath.Join(dir, statsFile)); !os.IsNotExist(err) {
			t.Errorf("%s: stats file was written", name)
		}
	}
}
