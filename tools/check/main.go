// check reads index.json the way YAAP Radio's plugin hub does and says what's wrong with it, and keeps the
// README's table in step with it.
//
//	go run ./tools/check            check index.json and that the README's table matches it
//	go run ./tools/check -write     write the README's table from index.json
//	go run ./tools/check -remote    also check each plugin's newest GitHub release (GITHUB_TOKEN helps)
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type entry struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Repo        string   `json:"repo"`
	Kind        string   `json:"kind"`
	Services    []string `json:"services"`
	Needs       []string `json:"needs"`
	Author      string   `json:"author"`
	License     string   `json:"license"`
	Homepage    string   `json:"homepage"`
	Description string   `json:"description"`
	Coming      bool     `json:"coming"`
}

var (
	idRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)
	repoRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	known  = map[string]bool{"schema": true, "plugins": true}
	fields = map[string]bool{"id": true, "name": true, "repo": true, "kind": true, "services": true, "needs": true, "author": true,
		"license": true, "homepage": true, "description": true, "coming": true}
)

const begin, end = "<!-- plugins: made from index.json by tools/check -write -->", "<!-- /plugins -->"

func main() {
	write := flag.Bool("write", false, "write the README's table from index.json")
	remote := flag.Bool("remote", false, "check each plugin's newest release on GitHub")
	flag.Parse()
	raw, err := os.ReadFile("index.json")
	if err != nil {
		fail(err.Error())
	}
	list, problems := check(raw)
	readme, err := os.ReadFile("README.md")
	if err != nil {
		fail(err.Error())
	}
	table := tableFor(list)
	newReadme, ok := withTable(string(readme), table)
	switch {
	case !ok:
		problems = append(problems, "README.md: the table's markers are missing ("+begin+" … "+end+")")
	case *write:
		if err := os.WriteFile("README.md", []byte(newReadme), 0o644); err != nil {
			fail(err.Error())
		}
		fmt.Println("README.md: the table is written.")
	case newReadme != string(readme):
		problems = append(problems, "README.md: the table doesn't match index.json (run: go run ./tools/check -write)")
	}
	if *remote {
		for _, e := range list {
			if !e.Coming {
				problems = append(problems, checkRelease(e)...)
			}
		}
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println("✗", p)
		}
		os.Exit(1)
	}
	fmt.Printf("✓ %d plugins, all fine.\n", len(list))
}

func fail(s string) {
	fmt.Println("✗", s)
	os.Exit(1)
}

// check is what's wrong with index.json (and its plugins, as read).
func check(raw []byte) ([]entry, []string) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, []string{"index.json isn't JSON: " + err.Error()}
	}
	var out []string
	for k := range top {
		if !known[k] {
			out = append(out, fmt.Sprintf("index.json: unknown key %q", k))
		}
	}
	var rawList []map[string]json.RawMessage
	if err := json.Unmarshal(top["plugins"], &rawList); err != nil || len(rawList) == 0 {
		return nil, append(out, "index.json: \"plugins\" must be a list of plugins")
	}
	var list []entry
	if err := json.Unmarshal(top["plugins"], &list); err != nil {
		return nil, append(out, "index.json: "+err.Error())
	}
	ids, repos := map[string]bool{}, map[string]bool{}
	for i, e := range list {
		at := fmt.Sprintf("plugin %d (%s)", i+1, e.ID)
		for k := range rawList[i] {
			if !fields[k] {
				out = append(out, fmt.Sprintf("%s: unknown field %q", at, k))
			}
		}
		say := func(f string, a ...any) { out = append(out, at+": "+fmt.Sprintf(f, a...)) }
		switch {
		case !idRe.MatchString(e.ID):
			say("id must be lowercase letters, digits, - and _ (up to 40), as in its plugin.toml")
		case ids[e.ID]:
			say("another plugin has this id")
		}
		ids[e.ID] = true
		if !repoRe.MatchString(e.Repo) {
			say("repo must be owner/name on GitHub")
		} else if repos[strings.ToLower(e.Repo)] {
			say("another plugin has this repo")
		}
		repos[strings.ToLower(e.Repo)] = true
		if strings.TrimSpace(e.Name) == "" || len([]rune(e.Name)) > 30 {
			say("name: 1 to 30 characters")
		}
		if e.Kind != "source" && e.Kind != "player" {
			say("kind must be source (hands the station audio) or player (plays on its own app or device)")
		}
		if len(e.Services) == 0 {
			say("services: what it's for, e.g. [\"Jellyfin\"]")
		}
		if strings.TrimSpace(e.Author) == "" {
			say("author: who made it")
		}
		if strings.TrimSpace(e.License) == "" {
			say("license: its licence (e.g. MIT); the source must be public")
		}
		if n := len([]rune(e.Description)); n < 20 || n > 300 {
			say("description: one or two sentences (20 to 300 characters)")
		}
		if e.Homepage != "" && !strings.HasPrefix(e.Homepage, "https://") {
			say("homepage must be an https:// address")
		}
	}
	return list, out
}

func tableFor(list []entry) string {
	var b strings.Builder
	b.WriteString("| Plugin | Kind | What | By |\n|---|---|---|---|\n")
	for _, e := range list {
		what := strings.Join(e.Services, ", ")
		if e.Coming {
			what += " (coming)"
		}
		fmt.Fprintf(&b, "| [%s](https://github.com/%s) | %s | %s | %s |\n", cell(e.Name), e.Repo, e.Kind, cell(what), cell(e.Author))
	}
	return b.String()
}

func cell(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

func withTable(readme, table string) (string, bool) {
	a := strings.Index(readme, begin)
	z := strings.Index(readme, end)
	if a < 0 || z < a {
		return readme, false
	}
	return readme[:a+len(begin)] + "\n" + table + readme[z:], true
}

// checkRelease: the newest release has a zip for linux amd64 and arm64, each with a checksum, and its plugin.toml
// says the listed id, the release's version and the listed repo.
func checkRelease(e entry) []string {
	at := e.ID + " (" + e.Repo + ")"
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := getJSON("https://api.github.com/repos/"+e.Repo+"/releases/latest", &rel); err != nil {
		return []string{at + ": its newest release: " + err.Error()}
	}
	var out []string
	names := map[string]bool{}
	for _, a := range rel.Assets {
		names[a.Name] = true
	}
	for _, arch := range []string{"amd64", "arm64"} {
		found := false
		for _, a := range rel.Assets {
			n := strings.ToLower(a.Name)
			if !strings.HasSuffix(n, ".zip") || !strings.Contains(n, "linux") || !strings.Contains(n, arch) {
				continue
			}
			found = true
			if !strings.HasPrefix(a.Digest, "sha256:") && !names[a.Name+".sha256"] {
				out = append(out, at+": "+a.Name+" has no checksum (GitHub's digest or a .sha256 beside it)")
			}
			if arch == "amd64" {
				out = append(out, checkZip(at, a.URL, e, rel.Tag)...)
			}
		}
		if !found {
			out = append(out, fmt.Sprintf("%s: %s has no zip for linux-%s", at, rel.Tag, arch))
		}
	}
	return out
}

func checkZip(at, url string, e entry, tag string) []string {
	body, err := get(url, "application/octet-stream", 200<<20)
	if err != nil {
		return []string{at + ": its zip: " + err.Error()}
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return []string{at + ": its zip doesn't open: " + err.Error()}
	}
	for _, f := range zr.File {
		if f.Name != "plugin.toml" && !strings.HasSuffix(f.Name, "/plugin.toml") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return []string{at + ": plugin.toml: " + err.Error()}
		}
		m := plugin(r)
		r.Close()
		var out []string
		if m["id"] != e.ID {
			out = append(out, fmt.Sprintf("%s: plugin.toml's id is %q, the list says %q", at, m["id"], e.ID))
		}
		if strings.TrimPrefix(tag, "v") != m["version"] {
			out = append(out, fmt.Sprintf("%s: plugin.toml's version %q isn't the release's %s", at, m["version"], tag))
		}
		if !strings.EqualFold(m["repo"], e.Repo) {
			out = append(out, fmt.Sprintf("%s: plugin.toml's repo %q isn't the listed one (updates come from it)", at, m["repo"]))
		}
		if m["kind"] != e.Kind {
			out = append(out, fmt.Sprintf("%s: plugin.toml's kind %q, the list says %q", at, m["kind"], e.Kind))
		}
		return out
	}
	return []string{at + ": its zip has no plugin.toml"}
}

// plugin reads plugin.toml's [plugin] table's plain strings (all the check needs).
func plugin(r io.Reader) map[string]string {
	out := map[string]string{}
	in := false
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(l, "[") {
			in = l == "[plugin]"
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !in || !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if i := strings.Index(v, "\" #"); i >= 0 {
			v = v[:i+1]
		}
		out[strings.TrimSpace(k)] = strings.Trim(v, `"`)
	}
	return out
}

var client = &http.Client{Timeout: 2 * time.Minute}

func get(url, accept string, limit int64) ([]byte, error) {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "yaap-plugins-check")
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub said %s", res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, limit))
}

func getJSON(url string, v any) error {
	b, err := get(url, "application/vnd.github+json", 4<<20)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
