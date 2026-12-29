package main

import (
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	good := `{"schema": 1, "plugins": [{"id": "foo", "name": "Foo", "repo": "you/yaap-foo", "kind": "source", "services": ["Foo"],
	 "author": "You", "license": "MIT", "description": "Foo Music in the library browser."}]}`
	if list, p := check([]byte(good)); len(p) != 0 || len(list) != 1 {
		t.Fatalf("a good list: %v", p)
	}
	bad := `{"plugins": [
	 {"id": "Foo!", "name": "", "repo": "https://github.com/you/foo", "kind": "app", "author": "", "description": "short", "extra": 1},
	 {"id": "bar", "name": "Bar", "repo": "you/bar", "kind": "player", "services": ["Bar"], "author": "You", "license": "MIT", "description": "Bar on its own app or device."},
	 {"id": "bar", "name": "Bar 2", "repo": "You/Bar", "kind": "player", "services": ["Bar"], "author": "You", "license": "MIT", "description": "Bar again, on its own app."}]}`
	_, p := check([]byte(bad))
	all := strings.Join(p, "\n")
	for _, want := range []string{"id must be", "repo must be owner/name", "name: 1 to 30", "kind must be", "services:", "author:",
		"license:", "description:", `unknown field "extra"`, "another plugin has this id", "another plugin has this repo"} {
		if !strings.Contains(all, want) {
			t.Errorf("should say %q:\n%s", want, all)
		}
	}
}

func TestTable(t *testing.T) {
	readme := "# x\n" + begin + "\nold\n" + end + "\nrest\n"
	got, ok := withTable(readme, tableFor([]entry{{Name: "A|B", Repo: "o/a", Kind: "source", Services: []string{"S"}, Author: "Me", Coming: true}}))
	if !ok || !strings.Contains(got, "| [A\\|B](https://github.com/o/a) | source | S (coming) | Me |") || strings.Contains(got, "old") || !strings.HasSuffix(got, end+"\nrest\n") {
		t.Errorf("table:\n%s", got)
	}
}

func TestPluginToml(t *testing.T) {
	m := plugin(strings.NewReader("[plugin]\nid = \"foo\"  \nversion = \"0.2.0\" # the version\nkind = \"source\"\n[[settings]]\nid = \"no\"\n"))
	if m["id"] != "foo" || m["version"] != "0.2.0" || m["kind"] != "source" {
		t.Errorf("plugin.toml: %v", m)
	}
}
