// Builds the profile card (dark_mode.svg, light_mode.svg) and README.md from profile.json.
// Edit profile.json, then run `go run .`. The GitHub Action does the same daily
// with GITHUB_TOKEN so the stats stay current.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"
)

const (
	fontSize = 16
	lineH    = 21
	charW    = 9.63 // advance width of a 16px monospace glyph
	padX     = 34
	padY     = 58
	gapCols  = 5
	infoCols = 56
	keyCols  = 17
)

type item struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	URL   string `json:"url,omitempty"`
	Icon  string `json:"icon,omitempty"`
}

type section struct {
	Name  string `json:"name"`
	Items []item `json:"items"`
}

type link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type profile struct {
	Username string    `json:"username"`
	Header   string    `json:"header"`
	Logo     string    `json:"logo"`
	Sections []section `json:"sections"`
	Links    []link    `json:"links"`
}

type theme struct {
	bg, border, title, header, key, value, dots string
	logo                                        [2]string // gradient from top to bottom
	accents                                     []string  // one per section, cycled
}

// Kanagawa palette: "wave" for dark, "lotus" for light.
var themes = map[string]theme{
	"dark_mode.svg": {
		bg: "#1f1f28", border: "#363646", title: "#e46876", header: "#957fb8",
		key: "#7e9cd8", value: "#dcd7ba", dots: "#54546d",
		logo:    [2]string{"#e46876", "#c34043"},
		accents: []string{"#98bb6c", "#e6c384", "#d27e99", "#ffa066"},
	},
	"light_mode.svg": {
		bg: "#f7f3df", border: "#e5dfc0", title: "#c84053", header: "#624c83",
		key: "#4d699b", value: "#545464", dots: "#a6a69c",
		logo:    [2]string{"#d7474b", "#c84053"},
		accents: []string{"#6f894e", "#77713f", "#b35b79", "#cc6d00"},
	},
}

type stats struct{ repos, stars, contributions, followers string }

// row is one line of the info column: a section divider, a key/value pair,
// a pair of pairs (stats) or, if everything is empty, a blank line.
type row struct {
	divider    string
	header     bool
	accent     int
	key, value string
	pair       *[2]item
}

func main() {
	raw, err := os.ReadFile("profile.json")
	check(err)
	var p profile
	check(json.Unmarshal(raw, &p))

	logoRaw, err := os.ReadFile(p.Logo)
	check(err)
	logo := strings.Split(strings.TrimRight(string(logoRaw), "\n"), "\n")

	rows := buildRows(p, fetchStats(p.Username))
	for file, t := range themes {
		check(os.WriteFile(file, []byte(render(t, logo, rows)), 0o644))
	}
	check(os.WriteFile("README.md", []byte(readme(p)), 0o644))
}

func buildRows(p profile, s stats) []row {
	rows := []row{{divider: p.Header, header: true}}
	for i, sec := range p.Sections {
		if i > 0 {
			rows = append(rows, row{}, row{divider: sec.Name, accent: i - 1})
		}
		for _, it := range sec.Items {
			rows = append(rows, row{key: it.Key, value: it.Value})
		}
	}
	return append(rows,
		row{}, row{divider: "GitHub", accent: len(p.Sections) - 1},
		row{pair: &[2]item{{Key: "Repos", Value: s.repos}, {Key: "Stars", Value: s.stars}}},
		row{pair: &[2]item{{Key: "Beiträge/Jahr", Value: s.contributions}, {Key: "Follower", Value: s.followers}}},
	)
}

func render(t theme, logo []string, rows []row) string {
	logoCols := 0
	for _, l := range logo {
		logoCols = max(logoCols, utf8.RuneCountInString(l))
	}
	n := max(len(logo), len(rows))
	totalCols := float64(logoCols + gapCols + infoCols)
	width := padX*2 + int(totalCols*charW+0.5)
	height := padY + n*lineH + 22
	infoX := padX + float64(logoCols+gapCols)*charW
	// centre the logo vertically next to the info column
	logoY := padY + (len(rows)-len(logo))*lineH/2

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, 'DejaVu Sans Mono', 'Liberation Mono', monospace" font-size="%dpx">`+"\n", width, height, width, height, fontSize)
	b.WriteString("<title>Mirac – Profil</title>\n")
	fmt.Fprintf(&b, `<defs><linearGradient id="logo" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`+"\n", t.logo[0], t.logo[1])

	// Frame like the TUI panes on the portfolio site: rounded border, title sitting in the top edge.
	title := " ~/mirac61 "
	fmt.Fprintf(&b, `<rect x="1" y="11" width="%d" height="%d" rx="14" fill="%s" stroke="%s" stroke-width="1.5"/>`+"\n", width-2, height-12, t.bg, t.border)
	fmt.Fprintf(&b, `<rect x="24" y="9" width="%.1f" height="5" fill="%s"/>`+"\n", float64(utf8.RuneCountInString(title))*charW*0.875, t.bg)
	fmt.Fprintf(&b, `<text x="24" y="16" font-size="14px" fill="%s" xml:space="preserve">%s</text>`+"\n", t.title, title)

	// textLength pins every logo row to the grid even if the viewer's font
	// falls back to another font for braille or block characters.
	logoW := float64(logoCols) * charW
	fmt.Fprintf(&b, `<g fill="url(#logo)">`+"\n")
	for i, l := range logo {
		fmt.Fprintf(&b, `<text x="%d" y="%d" textLength="%.1f" lengthAdjust="spacingAndGlyphs" xml:space="preserve">%s</text>`+"\n",
			padX, logoY+i*lineH, logoW*float64(utf8.RuneCountInString(l))/float64(logoCols), html.EscapeString(l))
	}
	b.WriteString("</g>\n")

	fmt.Fprintf(&b, `<text xml:space="preserve" fill="%s">`+"\n", t.value)
	for i, r := range rows {
		y := padY + i*lineH
		var content string
		switch {
		case r.divider != "":
			content = divider(t, r)
		case r.pair != nil:
			half := infoCols / 2
			content = kv(t, r.pair[0].Key, r.pair[0].Value, half-3, keyCols) +
				fmt.Sprintf(`<tspan fill="%s"> │ </tspan>`, t.dots) +
				kv(t, r.pair[1].Key, r.pair[1].Value, half, 10)
		case r.key != "":
			content = kv(t, r.key, r.value, infoCols, keyCols)
		default:
			continue
		}
		fmt.Fprintf(&b, `<tspan x="%.1f" y="%d">%s</tspan>`+"\n", infoX, y, content)
	}
	b.WriteString("</text>\n</svg>\n")
	return b.String()
}

// kv renders "key: ....... value" so all values start in the same column.
func kv(t theme, key, value string, total, keyWidth int) string {
	k := key + ":"
	dots := max(1, keyWidth-utf8.RuneCountInString(k))
	used := utf8.RuneCountInString(k) + 1 + dots + 1 + utf8.RuneCountInString(value)
	pad := strings.Repeat(" ", max(0, total-used))
	return fmt.Sprintf(`<tspan fill="%s">%s</tspan> <tspan fill="%s">%s</tspan> %s%s`,
		t.key, html.EscapeString(k), t.dots, strings.Repeat(".", dots), html.EscapeString(value), pad)
}

func divider(t theme, r row) string {
	label, weight, color := "- "+r.divider+" ", "", t.accents[r.accent%len(t.accents)]
	if r.header {
		label, weight, color = r.divider+" ", ` font-weight="700"`, t.header
	}
	rule := strings.Repeat("─", infoCols-utf8.RuneCountInString(label))
	return fmt.Sprintf(`<tspan fill="%s"%s>%s</tspan><tspan fill="%s">%s</tspan>`,
		color, weight, html.EscapeString(label), t.dots, rule)
}

// readme writes the card plus a link row below it: GitHub shows SVGs as plain
// images, so links inside the card itself would not be clickable.
func readme(p profile) string {
	var b strings.Builder
	b.WriteString("<!-- Wird aus profile.json erzeugt. Änderungen dort machen, nicht hier. -->\n")
	b.WriteString(`<picture>
  <source media="(prefers-color-scheme: dark)" srcset="dark_mode.svg">
  <source media="(prefers-color-scheme: light)" srcset="light_mode.svg">
  <img src="dark_mode.svg" width="100%" alt="` + html.EscapeString(alt(p)) + `">
</picture>` + "\n\n")

	var projects []string
	for _, sec := range p.Sections {
		for _, it := range sec.Items {
			if it.URL != "" {
				icon := ""
				if it.Icon != "" {
					icon = fmt.Sprintf(`<img src="%s" width="20" height="20" align="absmiddle" alt=""> `, html.EscapeString(it.Icon))
				}
				projects = append(projects, fmt.Sprintf(`<a href="%s">%s<b>%s</b></a>`, html.EscapeString(it.URL), icon, html.EscapeString(it.Key)))
			}
		}
	}
	if len(projects) > 0 {
		b.WriteString(`<p align="center">` + strings.Join(projects, " &nbsp;&nbsp;&nbsp; ") + "</p>\n")
	}
	if len(p.Links) > 0 {
		var links []string
		for _, l := range p.Links {
			links = append(links, fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(l.URL), html.EscapeString(l.Label)))
		}
		b.WriteString(`<p align="center"><sub>` + strings.Join(links, " &nbsp;·&nbsp; ") + "</sub></p>\n")
	}
	return b.String()
}

// alt describes the card for screen readers, since the SVG itself is an image.
func alt(p profile) string {
	var parts []string
	for _, sec := range p.Sections {
		for _, it := range sec.Items {
			parts = append(parts, it.Key+": "+it.Value)
		}
	}
	return strings.Join(parts, "; ")
}

// fetchStats asks the GitHub GraphQL API for public numbers. Without a token
// (local preview) it shows dashes instead of failing.
func fetchStats(login string) stats {
	fallback := stats{"–", "–", "–", "–"}
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		return fallback
	}
	query := `query($login:String!){user(login:$login){
		followers{totalCount}
		repositories(ownerAffiliations:OWNER,privacy:PUBLIC,first:100){totalCount nodes{stargazerCount}}
		contributionsCollection{contributionCalendar{totalContributions}}}}`
	body, _ := json.Marshal(map[string]any{"query": query, "variables": map[string]string{"login": login}})

	req, _ := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stats:", err)
		return fallback
	}
	defer resp.Body.Close()

	var r struct {
		Data struct {
			User *struct {
				Followers    struct{ TotalCount int }
				Repositories struct {
					TotalCount int
					Nodes      []struct{ StargazerCount int }
				}
				ContributionsCollection struct {
					ContributionCalendar struct{ TotalContributions int }
				}
			}
		}
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil || r.Data.User == nil {
		fmt.Fprintln(os.Stderr, "stats: keine Daten", err)
		return fallback
	}
	u := r.Data.User
	stars := 0
	for _, n := range u.Repositories.Nodes {
		stars += n.StargazerCount
	}
	return stats{
		repos:         fmt.Sprint(u.Repositories.TotalCount),
		stars:         fmt.Sprint(stars),
		contributions: fmt.Sprint(u.ContributionsCollection.ContributionCalendar.TotalContributions),
		followers:     fmt.Sprint(u.Followers.TotalCount),
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
