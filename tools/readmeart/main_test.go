package main

import (
	"encoding/xml"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const root = "../.."

// The committed graphics must match the generator, so a hand edit or a
// forgotten `go run ./tools/readmeart` fails CI.
func TestCommittedGraphicsAreCurrent(t *testing.T) {
	for name, want := range render() {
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
		for name := range render() {
			own := strings.Contains(strings.TrimSuffix(name, ".svg")+"-", "-tr-") == (readme == "README.md")
			if used := strings.Contains(string(raw), outDir+"/"+name); used != own {
				t.Errorf("%s: reference to %s = %v, want %v", readme, name, used, own)
			}
		}
	}
}

// The embedded font holds only these characters; any other would fall back to a system font.
func TestTextsUseEmbeddedGlyphs(t *testing.T) {
	label := regexp.MustCompile(`<text[^>]*>([^<]*)</text>`)
	for name, svg := range render() {
		found := label.FindAllStringSubmatch(svg, -1)
		if len(found) == 0 {
			t.Errorf("%s has no text", name)
		}
		for _, m := range found {
			for _, r := range html.UnescapeString(m[1]) {
				if (r < ' ' || r > '~') && !strings.ContainsRune("ÇÖÜçöüĞğİıŞş’", r) {
					t.Errorf("%s: %q is not in the font (%q)", name, r, m[1])
				}
			}
		}
	}
}
