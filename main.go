// Builds the profile poster (dark_mode.svg, light_mode.svg) and README.md from profile.json.
// Edit profile.json, then run `go run .`. The GitHub Action does the same daily
// so the generated files stay in sync.
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"
	"unicode/utf8"
)

type kv struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type project struct {
	Name     string `json:"name"`
	Lang     string `json:"lang"`
	URL      string `json:"url"`
	Icon     string `json:"icon,omitempty"`
	Desc     string `json:"desc"`
	Tags     string `json:"tags"`
	Featured bool   `json:"featured"`
}

type link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
	Icon  string `json:"icon,omitempty"`
}

type profile struct {
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Headline  string    `json:"headline"`
	Tagline   string    `json:"tagline"`
	Intro     string    `json:"intro"`
	Available string    `json:"available"`
	Status    []kv      `json:"status"`
	Stack     []kv      `json:"stack"`
	StackLine string    `json:"stackline"`
	Projects  []project `json:"projects"`
	Links     []link    `json:"links"`
}

// Linear Style Reference tokens (Void -> Carbon -> Obsidian -> Graphite)
type theme struct {
	void, carbon, obsidian, graphite, smoke string
	paper, mist, fog, ash                   string
	pillBg, pillText                        string
	accent                                  string
	iris                                    string
}

var themes = map[string]theme{
	"dark_mode.svg": {
		void: "#111111", carbon: "#17191e", obsidian: "#1f2228",
		graphite: "#2b2f36", smoke: "#44494d",
		paper: "#ffffff", mist: "#cccccc", fog: "#888888", ash: "#62666d",
		pillBg: "#1f2228", pillText: "#edeef3",
		accent: "#3290ff",
		iris:   "#475ba1",
	},
	"light_mode.svg": {
		void: "#ffffff", carbon: "#f7f8fa", obsidian: "#edeef3",
		graphite: "#d9dde5", smoke: "#c3c9d3",
		paper: "#111111", mist: "#44494d", fog: "#62666d", ash: "#888888",
		pillBg: "#edeef3", pillText: "#44494d",
		accent: "#475ba1",
		iris:   "#3290ff",
	},
}

const (
	W    = 880
	sans = "'Inter Variable', 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif"
	mono = "G, 'Geist Mono', 'Berkeley Mono', ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
)

var fontFiles = map[int]string{
	300: "fonts/geist-mono-light.woff2",
	400: "fonts/geist-mono-regular.woff2",
	500: "fonts/geist-mono-medium.woff2",
}

func fontCSS() string {
	var b strings.Builder
	for _, w := range []int{300, 400, 500} {
		data, err := os.ReadFile(fontFiles[w])
		check(err)
		fmt.Fprintf(&b, "@font-face{font-family:G;font-weight:%d;src:url(data:font/woff2;base64,%s) format('woff2')}\n", w, base64.StdEncoding.EncodeToString(data))
	}
	return b.String()
}

func main() {
	raw, err := os.ReadFile("profile.json")
	check(err)
	var p profile
	check(json.Unmarshal(raw, &p))

	css := fontCSS()
	for file, t := range themes {
		check(os.WriteFile(file, []byte(render(t, p, css)), 0o644))
	}
	check(os.WriteFile("README.md", []byte(readme(p)), 0o644))
}

func esc(s string) string { return html.EscapeString(s) }

func shortURL(u string) string {
	u = strings.TrimPrefix(u, "mailto:")
	u = strings.TrimPrefix(u, "https://")
	return strings.TrimPrefix(u, "www.")
}

func wrap(s string, n int) []string {
	var lines []string
	cur := ""
	for _, w := range strings.Fields(s) {
		switch {
		case cur == "":
			cur = w
		case utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(w) > n:
			lines = append(lines, cur)
			cur = w
		default:
			cur += " " + w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return strings.TrimSpace(string(r[:max-1])) + "…"
}

func render(t theme, p profile, css string) string {
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }

	const (
		px     = 48
		innerW = W - 2*px // 784px
	)

	// 1. TOP NAV BAR (transparent over Void canvas)
	w(`<circle cx="%d" cy="40" r="6" fill="none" stroke="%s" stroke-width="1.5"/>`, px+6, t.paper)
	w(`<path d="M %d 40 L %d 34" stroke="%s" stroke-width="1.5"/>`, px+6, px+6, t.iris)
	w(`<text x="%d" y="44" font-family="%s" font-size="13" font-weight="500" fill="%s">%s</text>`, px+20, sans, t.paper, esc(strings.ToLower(p.Username)))
	w(`<text x="%d" y="44" font-family="%s" font-size="13" fill="%s">/  %s</text>`, px+82, sans, t.fog, esc(p.Tagline))

	// Right-aligned Linear high-contrast Pill CTA
	pillText := "Offen für Anfragen"
	if len(p.Status) > 0 {
		pillText = p.Status[0].Key + " · " + p.Status[0].Value
	}
	pillW := 190
	pillX := W - px - pillW
	w(`<rect x="%d" y="26" width="%d" height="28" rx="14" fill="%s"/>`, pillX, pillW, t.pillBg)
	w(`<circle class="pulse" cx="%d" cy="40" r="3.5" fill="%s"/>`, pillX+15, t.accent)
	w(`<text x="%d" y="44" font-family="%s" font-size="12" font-weight="500" fill="%s">%s</text>`, pillX+26, sans, t.pillText, pillText)

	// Hairline divider under nav
	w(`<line x1="%d" y1="70" x2="%d" y2="70" stroke="%s" stroke-width="1"/>`, px, W-px, t.graphite)

	// 2. HERO BLOCK (Linear tight tracking -0.022em, weight 500)
	w(`<text x="%d" y="138" font-family="%s" font-size="52" font-weight="500" letter-spacing="-1.15" fill="%s">%s</text>`, px-2, sans, t.paper, esc(p.Name))
	w(`<text x="%d" y="170" font-family="%s" font-size="17" font-weight="400" letter-spacing="-0.2" fill="%s">%s</text>`, px, sans, t.mist, esc(p.Headline))

	y := 204
	for _, l := range wrap(p.Intro, 94) {
		w(`<text x="%d" y="%d" font-family="%s" font-size="14" fill="%s">%s</text>`, px, y, sans, t.fog, esc(l))
		y += 22
	}

	// 3. PRODUCT UI FRAME (Linear Workspace / Issue-List Showcase)
	y += 26
	var featured []project
	for _, pr := range p.Projects {
		if pr.Featured && len(featured) < 4 {
			featured = append(featured, pr)
		}
	}

	const (
		headerH = 42
		rowH    = 62
	)
	frameH := headerH + len(featured)*rowH

	w(`<rect x="%d" y="%d" width="%d" height="%d" rx="12" fill="%s" stroke="%s" stroke-width="1"/>`, px, y, innerW, frameH, t.carbon, t.graphite)

	// Workspace Window Header (Obsidian #161718 top strip)
	w(`<path d="M %d %d Q %d %d %d %d L %d %d Q %d %d %d %d L %d %d L %d %d Z" fill="%s"/>`,
		px+1, y+12, px+1, y+1, px+12, y+1,
		px+innerW-12, y+1, px+innerW-1, y+1, px+innerW-1, y+12,
		px+innerW-1, y+headerH, px+1, y+headerH, t.obsidian)
	w(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1"/>`, px, y+headerH, px+innerW, y+headerH, t.graphite)

	// Header left: Workspace breadcrumb
	w(`<circle cx="%d" cy="%d" r="4" fill="%s"/>`, px+20, y+21, t.iris)
	w(`<text x="%d" y="%d" font-family="%s" font-size="12.5" font-weight="500" fill="%s">Mirac61</text>`, px+32, y+25, sans, t.mist)
	w(`<text x="%d" y="%d" font-family="%s" font-size="12" fill="%s">›</text>`, px+86, y+25, sans, t.ash)
	w(`<text x="%d" y="%d" font-family="%s" font-size="12.5" fill="%s">Projekte</text>`, px+98, y+25, sans, t.fog)

	// Header right: selected-project count + GitHub handle
	w(`<rect x="%d" y="%d" width="88" height="20" rx="4" fill="%s" fill-opacity="0.05"/>`, px+innerW-236, y+11, t.paper)
	w(`<text x="%d" y="%d" font-family="%s" font-size="11" fill="%s">%d Projekte</text>`, px+innerW-228, y+25, mono, t.fog, len(featured))
	w(`<text x="%d" y="%d" font-family="%s" font-size="11" text-anchor="end" fill="%s">github.com/%s</text>`, px+innerW-18, y+25, mono, t.ash, esc(p.Username))

	// Project rows
	ry := y + headerH
	for i, pr := range featured {
		if i > 0 {
			w(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1"/>`, px+1, ry, px+innerW-1, ry, t.graphite)
		}

		// Numbered project index instead of a decorative issue identifier.
		w(`<text x="%d" y="%d" font-family="%s" font-size="11.5" fill="%s">%02d</text>`, px+20, ry+26, mono, t.ash, i+1)

		// Project Title (Paper, weight 500)
		w(`<text x="%d" y="%d" font-family="%s" font-size="14" font-weight="500" fill="%s">%s</text>`, px+50, ry+26, sans, t.paper, esc(pr.Name))

		// One-line Description below title (Fog)
		w(`<text x="%d" y="%d" font-family="%s" font-size="12.5" fill="%s">%s</text>`, px+50, ry+46, sans, t.fog, esc(truncate(pr.Desc, 78)))

		// Neutral language badge
		langW := int(float64(utf8.RuneCountInString(pr.Lang))*6.6) + 14
		langX := px + innerW - 20 - langW
		w(`<rect x="%d" y="%d" width="%d" height="20" rx="4" fill="%s" stroke="%s"/>`, langX, ry+14, langW, t.obsidian, t.graphite)
		w(`<text x="%d" y="%d" font-family="%s" font-size="10.5" fill="%s">%s</text>`, langX+7, ry+28, mono, t.mist, esc(pr.Lang))

		// Secondary stack tags (subtle mono right-aligned below language)
		w(`<text x="%d" y="%d" font-family="%s" font-size="10.5" text-anchor="end" fill="%s">%s</text>`, px+innerW-20, ry+46, mono, t.ash, esc(pr.Tags))

		ry += rowH
	}

	// 4. BOTTOM TECH STACK STRIP
	y += frameH + 34
	w(`<text x="%d" y="%d" font-family="%s" font-size="10.5" letter-spacing="1.2" fill="%s">STACK</text>`, px, y, mono, t.ash)

	var stackItems []string
	for _, raw := range strings.Split(p.StackLine, "·") {
		if s := strings.TrimSpace(raw); s != "" {
			stackItems = append(stackItems, s)
		}
	}
	w(`<text x="%d" y="%d" font-family="%s" font-size="12" fill="%s">%s</text>`, px+56, y, mono, t.fog, esc(strings.Join(stackItems, "  ·  ")))

	height := y + 34

	var out strings.Builder
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, height, W, height)
	fmt.Fprintf(&out, "<title>%s – Profil</title>\n", esc(p.Name))
	out.WriteString("<style>\n" + css + `.pulse{animation:pulse 2.4s ease-in-out infinite}
@keyframes pulse{50%{opacity:.3}}
@media (prefers-reduced-motion:reduce){.pulse{animation:none}}
</style>` + "\n")

	fmt.Fprintf(&out, `<rect width="%d" height="%d" rx="12" fill="%s"/>`+"\n", W, height, t.void)
	fmt.Fprintf(&out, `<rect x="1" y="1" width="%d" height="%d" rx="11" fill="none" stroke="%s" stroke-width="1"/>`+"\n", W-2, height-2, t.graphite)
	out.WriteString(b.String())
	out.WriteString("</svg>\n")
	return out.String()
}

func readme(p profile) string {
	var b strings.Builder
	b.WriteString("<!-- Wird aus profile.json erzeugt. Änderungen dort machen, nicht hier. -->\n")
	b.WriteString(`<picture>
  <source media="(prefers-color-scheme: dark)" srcset="dark_mode.svg">
  <source media="(prefers-color-scheme: light)" srcset="light_mode.svg">
  <img src="dark_mode.svg" width="100%" alt="` + esc(p.Name+": "+p.Tagline) + `">
</picture>` + "\n\n")

	b.WriteString("<p align=\"center\">\n<strong>" + esc(p.Headline) + "</strong><br>\n")
	b.WriteString(esc(p.Tagline) + "<br>\n")
	b.WriteString(esc(p.Available) + "\n</p>\n\n<p align=\"center\">\n")
	var links []string
	for _, l := range p.Links {
		icon := ""
		if l.Icon != "" {
			icon = fmt.Sprintf(`<img src="%s" width="16" height="16" align="absmiddle" alt=""> `, esc(l.Icon))
		}
		label := l.Label
		if strings.HasPrefix(l.URL, "mailto:") {
			label = shortURL(l.URL)
		}
		links = append(links, fmt.Sprintf("%s[%s](%s)", icon, label, l.URL))
	}
	b.WriteString(strings.Join(links, " · ") + "\n</p>\n\n")

	b.WriteString("## Ausgewählte Projekte\n\n")
	for _, pr := range p.Projects {
		if !pr.Featured {
			continue
		}
		icon := ""
		if pr.Icon != "" {
			icon = fmt.Sprintf(`<img src="%s" width="20" height="20" align="absmiddle" alt=""> `, esc(pr.Icon))
		}
		fmt.Fprintf(&b, "<h3><a href=\"%s\">%s%s</a></h3>\n\n", esc(pr.URL), icon, esc(pr.Name))
		fmt.Fprintf(&b, "%s\n\n", esc(pr.Desc))
		var tags []string
		for _, tag := range strings.Split(pr.Tags, "·") {
			if t := strings.TrimSpace(tag); t != "" {
				tags = append(tags, "`"+esc(t)+"`")
			}
		}
		fmt.Fprintf(&b, "%s\n\n---\n\n", strings.Join(tags, " "))
	}

	b.WriteString("## Technischer Schwerpunkt\n\n")
	for _, item := range p.Stack {
		var tags []string
		for _, technology := range strings.Split(item.Value, ",") {
			if t := strings.TrimSpace(technology); t != "" {
				tags = append(tags, "`"+esc(t)+"`")
			}
		}
		fmt.Fprintf(&b, "**%s**  %s<br>\n", esc(item.Key), strings.Join(tags, " · "))
	}

	var otherProjects []string
	for _, pr := range p.Projects {
		if !pr.Featured {
			otherProjects = append(otherProjects, fmt.Sprintf("[%s](%s)", esc(pr.Name), esc(pr.URL)))
		}
	}
	if len(otherProjects) > 0 {
		fmt.Fprintf(&b, "\nWeitere Projekte: %s\n", strings.Join(otherProjects, " · "))
	}
	return b.String()
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
