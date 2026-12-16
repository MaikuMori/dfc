package storage

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestLocalImages(t *testing.T) {
	body := "Intro text.\n\n![shot](assets/a.png)\n\nInline ![b](b.png) stays text.\n\n" +
		"```\n![c](c.png)\n```\n\n- ![d](d.png)\n\n![remote](https://x.test/e.png)\n\n" +
		"![data](data:image/png;base64,AAAA)\n\n![file](file:///tmp/f.png)\n"
	got := LocalImages(body)
	want := []ImageRef{
		{Alt: "shot", Dest: "assets/a.png", StartLine: 2, EndLine: 3},
		{Alt: "file", Dest: "file:///tmp/f.png", StartLine: 16, EndLine: 17},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LocalImages:\n got %+v\nwant %+v", got, want)
	}
}

func TestLocalImagesNone(t *testing.T) {
	if got := LocalImages("no pictures here"); got != nil {
		t.Fatalf("got %+v, want nil", got)
	}
}

func TestResolveImage(t *testing.T) {
	task := filepath.Join("/data", "projects", "p", "01abc-task.md")
	cases := map[string]string{
		"assets/a.png":        filepath.Join("/data", "projects", "p", "assets", "a.png"),
		"assets/my%20pic.png": filepath.Join("/data", "projects", "p", "assets", "my pic.png"),
		"/abs/x.png":          filepath.FromSlash("/abs/x.png"),
		"file:///tmp/f.png":   filepath.FromSlash("/tmp/f.png"),
	}
	for dest, want := range cases {
		if got := ResolveImage(task, dest); got != want {
			t.Errorf("ResolveImage(%q) = %q, want %q", dest, got, want)
		}
	}
}
