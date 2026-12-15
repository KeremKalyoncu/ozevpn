// Command readmeart draws the SVG graphics used by README.md and README.en.md.
//
//	go run ./tools/readmeart           redraw from stats.json
//	go run ./tools/readmeart -refresh  fetch the current audit results first
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	statsFile = "tools/readmeart/stats.json"
	outDir    = "assets/readme"
)

// Stats holds the audit results shown on the trust board. Only measured values
// belong here; everything else is static text in art.go.
type Stats struct {
	Date           string  `json:"date"`
	BestPassing    int     `json:"best_practices_passing"`
	BestSilver     int     `json:"best_practices_silver"`
	Scorecard      float64 `json:"scorecard"`
	ScorecardTens  int     `json:"scorecard_checks_at_10"`
	ScorecardTotal int     `json:"scorecard_checks"`
	SonarPassed    bool    `json:"sonar_quality_gate_passed"`
	SonarSecurity  string  `json:"sonar_security_grade"`
	ReuseOK        bool    `json:"reuse_compliant"`
}

type sources struct {
	bestPractices, scorecard, sonar, reuse string
}

var live = sources{
	bestPractices: "https://www.bestpractices.dev/projects/17200.json",
	scorecard:     "https://api.scorecard.dev/projects/github.com/KeremKalyoncu/ozevpn",
	sonar:         "https://sonarcloud.io/api/measures/component?component=KeremKalyoncu_ozevpn&metricKeys=alert_status,security_rating",
	reuse:         "https://api.reuse.software/status/github.com/KeremKalyoncu/ozevpn",
}

var client = &http.Client{Timeout: 30 * time.Second}

func getJSON(url string, out any) error {
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

func fetch(src sources, now time.Time) (Stats, error) {
	var best struct {
		Passing int `json:"badge_percentage_0"`
		Silver  int `json:"badge_percentage_1"`
	}
	var card struct {
		Score  float64 `json:"score"`
		Checks []struct {
			Score int `json:"score"`
		} `json:"checks"`
	}
	var sonar struct {
		Component struct {
			Measures []struct {
				Metric string `json:"metric"`
				Value  string `json:"value"`
			} `json:"measures"`
		} `json:"component"`
	}
	var reuse struct {
		Status string `json:"status"`
	}
	for url, out := range map[string]any{
		src.bestPractices: &best,
		src.scorecard:     &card,
		src.sonar:         &sonar,
		src.reuse:         &reuse,
	} {
		if err := getJSON(url, out); err != nil {
			return Stats{}, err
		}
	}

	s := Stats{
		Date:           now.UTC().Format(time.DateOnly),
		BestPassing:    best.Passing,
		BestSilver:     best.Silver,
		Scorecard:      card.Score,
		ScorecardTotal: len(card.Checks),
		ReuseOK:        reuse.Status == "compliant",
	}
	for _, c := range card.Checks {
		if c.Score == 10 {
			s.ScorecardTens++
		}
	}
	for _, m := range sonar.Component.Measures {
		switch m.Metric {
		case "alert_status":
			s.SonarPassed = m.Value == "OK"
		case "security_rating":
			// SonarCloud reports ratings as 1.0 (A) to 5.0 (E).
			grades := map[string]string{"1.0": "A", "2.0": "B", "3.0": "C", "4.0": "D", "5.0": "E"}
			s.SonarSecurity = grades[m.Value]
		}
	}
	if s.ScorecardTotal == 0 || s.SonarSecurity == "" {
		return Stats{}, fmt.Errorf("incomplete audit data: %+v", s)
	}
	return s, nil
}

func loadStats(path string) (Stats, error) {
	var s Stats
	raw, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s)
}

// run works relative to the repository root.
func run(root string, refresh bool, src sources) error {
	path := filepath.Join(root, statsFile)
	if refresh {
		s, err := fetch(src, time.Now())
		if err != nil {
			return err
		}
		raw, err := json.MarshalIndent(s, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
			return err
		}
	}
	s, err := loadStats(path)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, outDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, svg := range render(s) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(svg), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	refresh := flag.Bool("refresh", false, "fetch the current audit results before drawing")
	flag.Parse()
	if err := run(".", *refresh, live); err != nil {
		log.Fatal(err)
	}
}
