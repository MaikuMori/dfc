package ui

import (
	"strings"
	"testing"

	"github.com/MaikuMori/dfc/internal/storage"
)

func TestProgressBadge(t *testing.T) {
	if got := progressBadge(storage.Task{Details: "no boxes here"}); got != "" {
		t.Errorf("badge for boxless task = %q, want empty", got)
	}
	if got := progressBadge(storage.Task{Details: "- [x] a\n- [ ] b\n- [ ] c"}); got != "[1/3]" {
		t.Errorf("badge = %q, want [1/3]", got)
	}
	if got := progressBadge(storage.Task{Details: "- [x] a\n- [x] b"}); got != "[2/2]" {
		t.Errorf("badge = %q, want [2/2]", got)
	}
}

func TestCheckboxGlyphsUseAppIcons(t *testing.T) {
	if markdownStyles.Task.Ticked != iconDone+tickedMark+" " {
		t.Errorf("ticked glyph = %q, want %q", markdownStyles.Task.Ticked, iconDone+tickedMark+" ")
	}
	if markdownStyles.Task.Unticked != iconOpen+" " {
		t.Errorf("unticked glyph = %q, want %q", markdownStyles.Task.Unticked, iconOpen+" ")
	}
}

// foregrounds lists the foreground color attributes a rendered line sets.
func foregrounds(line string) []string {
	var fgs []string
	for _, sgr := range ansiSGR.FindAllString(line, -1) {
		for _, attr := range sgrAttrs(sgrParams(sgr)) {
			if isForeground(attr) {
				fgs = append(fgs, strings.Join(attr, ";"))
			}
		}
	}
	return fgs
}

// muted reports whether every foreground a line sets is styleCheckDone's.
func muted(line string) bool {
	want := sgrParams(checkDoneOn)
	fgs := foregrounds(line)
	for _, fg := range fgs {
		if fg != want {
			return false
		}
	}
	return len(fgs) > 0
}

func TestDimDoneTasksWithoutMarkIsPassthrough(t *testing.T) {
	in := iconDone + " looks done\n" + iconOpen + " open"
	if out := dimDoneTasks(in); out != in {
		t.Errorf("text without a ticked item changed:\n got %q\nwant %q", out, in)
	}
}

func TestDimDoneTasksMutesWholeItems(t *testing.T) {
	src := strings.Join([]string{
		"- [x] wire the settings page (`/api/settings`) to the profile endpoint (`/api/profile`) and the avatar upload",
		"- [x] try it in real browsers: Firefox on Android, Chrome on a Mac and Safari on an iPhone, covering sign-in by link and by invitation, uploads, the export screen and every error page",
		"- [ ] open with `code` and a [link](https://example.com)",
		"  - [x] nested done with *emphasis*",
		"- [x] done with [a link](https://example.com) and **bold** #later",
		"",
		iconDone + " prose that starts with a check",
	}, "\n")
	for width := 30; width <= 80; width++ {
		rendered := renderMarkdown(src, width, false)
		out := dimDoneTasks(rendered)
		if strings.Contains(out, tickedMark) {
			t.Fatalf("width %d: the ticked mark is left in the output", width)
		}
		if got, want := ansiSGR.ReplaceAllString(out, ""), strings.ReplaceAll(ansiSGR.ReplaceAllString(rendered, ""), tickedMark, ""); got != want {
			t.Fatalf("width %d: dimming changed the text:\n got %q\nwant %q", width, got, want)
		}
		want, codeBg := false, false
		for _, line := range strings.Split(out, "\n") {
			text := strings.TrimSpace(ansiSGR.ReplaceAllString(line, ""))
			switch {
			case text == "":
				want = false
				continue
			case strings.HasPrefix(text, iconOpen):
				want = false
			case strings.HasPrefix(text, iconDone):
				want = !strings.Contains(text, "prose")
			}
			if muted(line) != want {
				t.Fatalf("width %d: muted = %v, want %v for %q", width, !want, want, text)
			}
			if want && strings.Contains(text, "/api") {
				for _, sgr := range ansiSGR.FindAllString(line, -1) {
					codeBg = codeBg || hasBackground(sgr)
				}
			}
		}
		if !codeBg {
			t.Fatalf("width %d: a code span in a done item lost its background", width)
		}
	}
}

func TestMuteLineKeepsBackgroundsAndAttributes(t *testing.T) {
	line := "\x1b[38;5;252mplain \x1b[m\x1b[38;5;203;48;5;236m code \x1b[m\x1b[38;5;35;1mlink\x1b[m"
	out := muteLine(line)
	if got := ansiSGR.ReplaceAllString(out, ""); got != "plain  code link" {
		t.Fatalf("text = %q", got)
	}
	if !muted(out) {
		t.Fatalf("foregrounds = %v, want only %q", foregrounds(out), sgrParams(checkDoneOn))
	}
	for _, keep := range []string{"\x1b[48;5;236m", "\x1b[1m"} {
		if !strings.Contains(out, keep) {
			t.Errorf("muted line lost %q: %q", keep, out)
		}
	}
}

func TestRenderRowBadgeSupersedesDetailsDot(t *testing.T) {
	task := storage.Task{Description: "Ship it", Details: "- [x] a\n- [ ] b", Status: storage.StatusOpen}
	row := renderRow(task, "", false, false, 40, nil)
	if !strings.Contains(row, "[1/2]") {
		t.Errorf("row missing progress badge: %q", row)
	}
	if strings.Contains(row, iconHasDetails) {
		t.Errorf("row should drop the details dot when a badge is shown: %q", row)
	}
}

func TestRenderRowKeepsDetailsDotWithoutCheckboxes(t *testing.T) {
	task := storage.Task{Description: "Note", Details: "some prose", Status: storage.StatusOpen}
	row := renderRow(task, "", false, false, 40, nil)
	if !strings.Contains(row, iconHasDetails) {
		t.Errorf("row missing details dot: %q", row)
	}
}
