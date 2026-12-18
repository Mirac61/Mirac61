// Builds README.md from profile.json. Edit profile.json, then run `go run .`.
package main

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"strings"
)

type kv struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type project struct {
	Name     string `json:"name"`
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
	Name      string    `json:"name"`
	Headline  string    `json:"headline"`
	Tagline   string    `json:"tagline"`
	Available string    `json:"available"`
	Stack     []kv      `json:"stack"`
	Projects  []project `json:"projects"`
	Links     []link    `json:"links"`
}

func main() {
	raw, err := os.ReadFile("profile.json")
	check(err)
	var p profile
	check(json.Unmarshal(raw, &p))
	check(os.WriteFile("README.md", []byte(readme(p)), 0o644))
}

func esc(s string) string { return html.EscapeString(s) }

func shortURL(u string) string {
	u = strings.TrimPrefix(u, "mailto:")
	u = strings.TrimPrefix(u, "https://")
	return strings.TrimPrefix(u, "www.")
}

func readme(p profile) string {
	var b strings.Builder
	b.WriteString("<!-- Wird aus profile.json erzeugt. Änderungen dort machen, nicht hier. -->\n")
	fmt.Fprintf(&b, "<h1 align=\"center\">%s</h1>\n\n", esc(p.Name))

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
