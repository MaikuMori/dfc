package ui

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/MaikuMori/dfc/internal/storage"
)

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
}

func TestImageBox(t *testing.T) {
	cases := []struct {
		w, h, maxCols, cols, rows int
	}{
		{100, 40, 80, 10, 2},   // natural size
		{2000, 400, 50, 50, 5}, // shrunk to width
		{100, 4000, 80, 1, 20}, // capped rows, narrowed to keep shape
	}
	for _, c := range cases {
		cols, rows := imageBox(c.w, c.h, c.maxCols)
		if cols != c.cols || rows != c.rows {
			t.Errorf("imageBox(%d,%d,%d) = %d,%d, want %d,%d", c.w, c.h, c.maxCols, cols, rows, c.cols, c.rows)
		}
	}
}

func TestImageSlotsReserveRows(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "assets", "a.png"), 200, 100)
	task := storage.Task{
		ID:      "01J9X7K3M8VQNH4Z7Y3PG2T5BD",
		Path:    filepath.Join(dir, "01j9x7k3m8-task.md"),
		Details: "Before.\n\n![a](assets/a.png)\n\n![missing](assets/nope.png)\n\nAfter.",
	}
	if !hasLocalImages(task) {
		t.Fatal("hasLocalImages = false")
	}
	src, paths := imageSource(task)
	if len(paths) != 2 || paths[0] == "" || paths[1] != "" {
		t.Fatalf("slot paths = %q", paths)
	}
	if !strings.Contains(src, imageSlotMarker+"0") || !strings.Contains(src, "![missing](assets/nope.png)") {
		t.Fatalf("source = %q", src)
	}

	rendered := "Before.\n\n" + imageSlotMarker + "0\n\nAfter."
	out, slots := placeImageSlots(rendered, paths, 40)
	if len(slots) != 1 {
		t.Fatalf("slots = %+v", slots)
	}
	s := slots[0]
	if s.line != 2 || s.cols != 20 || s.rows != 5 {
		t.Fatalf("slot = %+v, want line 2, 20x5", s)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 4+s.rows || lines[len(lines)-1] != "After." || strings.Contains(out, imageSlotMarker) {
		t.Fatalf("rendered = %q", out)
	}
}

// resetTermCaps restores the package's terminal caps when t ends.
func resetTermCaps(t *testing.T) {
	t.Helper()
	saved := termCapsNow()
	t.Cleanup(func() {
		currentTermCaps.Lock()
		defer currentTermCaps.Unlock()
		currentTermCaps.termCaps = saved
	})
}

func TestLinksShowURLWithoutKittyGraphics(t *testing.T) {
	resetTermCaps(t)
	const src = "see [the docs](https://example.com/docs)"
	const url = "https://example.com/docs"

	for _, tc := range []struct {
		proto   tea.ImageProtocol
		showURL bool
	}{
		{tea.ImageProtocolHalfBlocks, true},
		{tea.ImageProtocolSixel, true},
		{tea.ImageProtocolKitty, false},
	} {
		setImageSupport(tea.ImageSupportMsg{Protocol: tc.proto})
		out := ansi.Strip(renderMarkdown(src, 80, termCapsNow().inlineLinks))
		if !strings.Contains(out, "the docs") {
			t.Errorf("protocol %v: link text missing in %q", tc.proto, out)
		}
		if got := strings.Contains(out, url); got != tc.showURL {
			t.Errorf("protocol %v: URL shown = %v, want %v (%q)", tc.proto, got, tc.showURL, out)
		}
	}
}

func TestSetImageSupportKeepsCellSizeWhenUnreported(t *testing.T) {
	resetTermCaps(t)
	setImageSupport(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty, CellWidth: 8, CellHeight: 16})
	if setImageSupport(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty}) {
		t.Error("an identical report without cell size counted as a change")
	}
	if c := termCapsNow(); c.cellW != 8 || c.cellH != 16 || !c.inlineLinks {
		t.Errorf("caps = %+v", c)
	}
}
