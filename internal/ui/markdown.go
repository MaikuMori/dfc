package ui

import (
	"regexp"
	"strconv"
	"strings"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"

	"github.com/MaikuMori/dfc/internal/tag"
)

// markdownStyles is built once at package init. We start from glamour's
// dark/light standard styles, then strip the BlockPrefix/BlockSuffix from
// every heading level so the highlighted background hugs the title text
// instead of padding it with a leading/trailing space. That keeps the title
// aligned with the icon column in collapsed rows so tab-toggle doesn't jump.
//
// We pre-resolve to a static style at init rather than via
// glamour.WithAutoStyle() because the auto-style path probes the terminal
// over stdin and deadlocks against bubbletea's altscreen capture.
var markdownStyles = func() ansi.StyleConfig {
	base := styles.DarkStyleConfig
	if !hasDarkBG {
		base = styles.LightStyleConfig
	}
	// Drop the document-level left margin so rendered content sits flush
	// against column 0 and lines up with our icon prefix.
	base.Document.Margin = nil
	base.Document.BlockPrefix = ""
	base.Document.BlockSuffix = ""

	heads := []*ansi.StyleBlock{
		&base.H1, &base.H2, &base.H3, &base.H4, &base.H5, &base.H6,
	}
	for _, h := range heads {
		// Strip the " Title " padding inside the highlighted background and
		// drop heading-level left margin so the title aligns with non-heading
		// content at column 0.
		h.BlockPrefix = ""
		h.BlockSuffix = ""
		h.Prefix = ""
		h.Suffix = ""
		h.Margin = nil
		h.Indent = nil
	}
	// Render checkbox list items with the app's own status icons so sub-tasks
	// read like the top-level list (○ outstanding, ✓ done) instead of glamour's
	// bracket form.
	base.Task.Ticked = iconDone + tickedMark + " "
	base.Task.Unticked = iconOpen + " "
	return base
}()

// tickedMark follows the glyph of a checked task item, so dimDoneTasks finds
// those items without matching their text. A word joiner is zero width, and
// glamour passes it through untouched.
const tickedMark = "\u2060"

// ansiSGR matches the SGR escape sequences glamour emits for color and text
// attributes — enough to recover the plain text of a rendered line.
var ansiSGR = regexp.MustCompile("\x1b\\[[0-9;]*m")

// glamourRun matches one of glamour's colored runs: an opening SGR (with
// params), the run's text (no inner escapes), and the closing reset. glamour
// emits each wrapped line as such a run, so pillTags can recolor tag spans
// inside it.
var glamourRun = regexp.MustCompile("\x1b\\[[0-9;]+m[^\x1b]*\x1b\\[0?m")

// pillOpen / pillClose are styleTag's raw enter/exit sequences, captured once
// so pillTags can wrap a tag's bytes inside an existing glamour run.
var pillOpen, pillClose = func() (string, string) {
	on, off, _ := strings.Cut(styleTag.Render("\x00"), "\x00")
	return on, off
}()

// sgrAttrs splits an SGR sequence's parameters (e.g. "38;5;228;48;5;63") into
// one group per attribute, keeping an extended color's value with its
// introducer so a value of 38 or 48 isn't read as one.
func sgrAttrs(params string) [][]string {
	if params == "" {
		return nil
	}
	ps := strings.Split(params, ";")
	var attrs [][]string
	for i := 0; i < len(ps); i++ {
		n := 1
		switch ps[i] {
		case "38", "48", "58": // 38;5;n or 38;2;r;g;b
			if i+1 < len(ps) && ps[i+1] == "5" {
				n = 3
			} else if i+1 < len(ps) && ps[i+1] == "2" {
				n = 5
			}
		}
		attrs = append(attrs, ps[i:min(i+n, len(ps))])
		i += n - 1
	}
	return attrs
}

// sgrParams is the parameter string of an SGR sequence like "\x1b[1;31m".
func sgrParams(sgr string) string {
	return strings.TrimSuffix(strings.TrimPrefix(sgr, "\x1b["), "m")
}

// isForeground reports whether an SGR attribute sets the foreground color.
func isForeground(attr []string) bool {
	if strings.HasPrefix(attr[0], "38") { // 38;5;n, 38;2;r;g;b, or 38:…
		return true
	}
	n, err := strconv.Atoi(attr[0])
	return err == nil && ((n >= 30 && n <= 37) || n == 39 || (n >= 90 && n <= 97))
}

// hasBackground reports whether an SGR sequence (e.g. "\x1b[38;5;228;48;5;63m")
// sets a background color.
func hasBackground(sgr string) bool {
	for _, attr := range sgrAttrs(sgrParams(sgr)) {
		if attr[0] == "48" || strings.HasPrefix(attr[0], "48:") {
			return true
		}
		if n, err := strconv.Atoi(attr[0]); err == nil &&
			((n >= 40 && n <= 47) || (n >= 100 && n <= 107)) {
			return true
		}
	}
	return false
}

// pillTags repaints inline #tags in glamour's rendered output as pills. It runs
// after word-wrap, so recoloring a finished run is zero-width and can't disturb
// layout. For each colored run that holds tags, the run's text is split and
// each tag span is wrapped in the pill style while the run's own color is
// re-applied around the rest. Runs with a background (headings, code blocks)
// are left alone so their styling isn't broken.
func pillTags(s string) string {
	if !strings.Contains(s, "#") {
		return s
	}
	return glamourRun.ReplaceAllStringFunc(s, func(run string) string {
		openEnd := strings.IndexByte(run, 'm') + 1
		closeStart := strings.LastIndex(run, "\x1b[")
		open, closer, text := run[:openEnd], run[closeStart:], run[openEnd:closeStart]
		if hasBackground(open) {
			return run // background run (heading / code block): leave it
		}
		spans := tag.Spans(text)
		if len(spans) == 0 {
			return run
		}
		var b strings.Builder
		prev := 0
		for _, sp := range spans {
			if sp.Start > prev {
				b.WriteString(open + text[prev:sp.Start] + closer)
			}
			b.WriteString(pillOpen + text[sp.Start:sp.End] + pillClose)
			prev = sp.End
		}
		if prev < len(text) {
			b.WriteString(open + text[prev:] + closer)
		}
		return b.String()
	})
}

// checkDoneOn is styleCheckDone's raw enter sequence, which muteLine
// re-applies after each of glamour's own sequences.
var checkDoneOn = func() string {
	on, _, _ := strings.Cut(styleCheckDone.Render("\x00"), "\x00")
	return on
}()

// enumerated matches the start of a numbered list item as glamour draws it.
var enumerated = regexp.MustCompile(`^[0-9]+\. `)

// dimDoneTasks mutes each checked task item in glamour's output so finished
// sub-tasks recede next to the outstanding ones, and drops the tickedMark
// that finds them. An item runs from its glyph's line to a blank line or the
// next list item: glamour sets every list off from the blocks around it with
// a blank line.
func dimDoneTasks(s string) string {
	if !strings.Contains(s, tickedMark) {
		return s
	}
	lines := strings.Split(s, "\n")
	for i := 0; i < len(lines); i++ {
		if !strings.Contains(lines[i], iconDone+tickedMark) {
			continue
		}
		lines[i] = muteLine(lines[i])
		for i+1 < len(lines) && !endsTaskItem(lines[i+1]) {
			i++
			lines[i] = muteLine(lines[i])
		}
	}
	return strings.ReplaceAll(strings.Join(lines, "\n"), tickedMark, "")
}

// endsTaskItem reports whether a rendered line is past the task item above
// it: a blank line, or the first line of another list item.
func endsTaskItem(line string) bool {
	text := strings.TrimSpace(ansiSGR.ReplaceAllString(line, ""))
	return text == "" ||
		strings.HasPrefix(text, iconDone) ||
		strings.HasPrefix(text, iconOpen+" ") ||
		strings.HasPrefix(text, markdownStyles.Item.BlockPrefix) ||
		enumerated.MatchString(text)
}

// muteLine repaints a rendered line in styleCheckDone's foreground. Glamour
// colors inline code, links and emphasis on their own, so each of its
// sequences loses only its foreground: backgrounds and attributes such as
// bold or underline stay.
func muteLine(line string) string {
	var b strings.Builder
	b.WriteString(checkDoneOn)
	last := 0
	for _, loc := range ansiSGR.FindAllStringIndex(line, -1) {
		b.WriteString(line[last:loc[0]])
		last = loc[1]
		params := sgrParams(line[loc[0]:loc[1]])
		var kept []string
		for _, attr := range sgrAttrs(params) {
			if !isForeground(attr) {
				kept = append(kept, strings.Join(attr, ";"))
			}
		}
		// A sequence that only set a foreground goes; an empty one is a reset
		// and stays.
		if params == "" || len(kept) > 0 {
			b.WriteString("\x1b[" + strings.Join(kept, ";") + "m")
		}
		b.WriteString(checkDoneOn)
	}
	b.WriteString(line[last:])
	b.WriteString("\x1b[m")
	return b.String()
}

// renderMarkdown turns the given markdown source into a styled, word-wrapped
// terminal string suitable for inline embedding. It returns the source
// unchanged on render failure rather than swallowing the content. With
// inlineLinks a link shows only its text, hyperlinked; otherwise the URL
// follows it.
func renderMarkdown(src string, width int, inlineLinks bool) string {
	if strings.TrimSpace(src) == "" {
		return ""
	}
	if width < 20 {
		width = 20
	}
	links := ansi.HyperlinkModeAuto
	if inlineLinks {
		links = ansi.HyperlinkModeInline
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(markdownStyles),
		glamour.WithWordWrap(width),
		glamour.WithEmoji(),
		glamour.WithHyperlinkMode(links),
	)
	if err != nil {
		return src
	}
	out, err := r.Render(src)
	if err != nil {
		return src
	}
	return trimBlankEdges(out)
}

// trimBlankEdges drops leading and trailing lines that contain only
// whitespace. Plain strings.Trim(out, "\n") doesn't help when glamour emits
// a line of spaces (its block-level vertical margin).
func trimBlankEdges(s string) string {
	lines := strings.Split(s, "\n")
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return strings.Join(lines[start:end], "\n")
}
