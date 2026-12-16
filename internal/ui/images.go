package ui

import (
	"fmt"
	"image"
	_ "image/gif" // register decoders for task images
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MaikuMori/dfc/internal/storage"
)

// maxImageRows caps how tall an inline image may get, so one picture can't
// push the rest of an expanded task out of reach.
const maxImageRows = 20

// imageSlotMarker stands in for a standalone image in the markdown handed to
// glamour; the rendered line that carries it becomes the image's rows.
const imageSlotMarker = "dfcimageslot"

// termCaps is what the terminal reported about drawing images. The cell size
// in pixels fixes an image's shape in cells; Bubble Tea assumes 10x20 until
// the terminal says otherwise.
type termCaps struct {
	cellW, cellH int
	// inlineLinks hides a link's URL behind its text. No query reports OSC 8
	// support, but every terminal with Kitty graphics has it, while some
	// Sixel terminals (xterm) don't.
	inlineLinks bool
}

var currentTermCaps = struct {
	sync.Mutex
	termCaps
}{termCaps: termCaps{cellW: 10, cellH: 20}}

func termCapsNow() termCaps {
	currentTermCaps.Lock()
	defer currentTermCaps.Unlock()
	return currentTermCaps.termCaps
}

// setImageSupport records the terminal's image support and says whether
// anything that affects rendering changed.
func setImageSupport(msg tea.ImageSupportMsg) bool {
	c := termCaps{cellW: msg.CellWidth, cellH: msg.CellHeight, inlineLinks: msg.Protocol == tea.ImageProtocolKitty}
	currentTermCaps.Lock()
	defer currentTermCaps.Unlock()
	if c.cellW <= 0 || c.cellH <= 0 {
		c.cellW, c.cellH = currentTermCaps.cellW, currentTermCaps.cellH
	}
	if c == currentTermCaps.termCaps {
		return false
	}
	currentTermCaps.termCaps = c
	return true
}

// imageEntry is one image file's header and, once decoded, its pixels.
// Decoding runs off the event loop; the header alone sizes the slot, so the
// layout is final before the pixels arrive.
type imageEntry struct {
	mod      time.Time
	w, h     int
	img      image.Image
	decoding bool
	err      error
}

var imageCache = struct {
	sync.Mutex
	m map[string]*imageEntry
}{m: map[string]*imageEntry{}}

// imageHeader returns the cached entry for path, reading the file's header
// when the cache has nothing current for it. nil means the file isn't a
// readable image.
func imageHeader(path string) *imageEntry {
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return nil
	}
	imageCache.Lock()
	defer imageCache.Unlock()
	if e, ok := imageCache.m[path]; ok && e.mod.Equal(fi.ModTime()) {
		if e.err != nil {
			return nil
		}
		return e
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	cfg, _, err := image.DecodeConfig(f)
	e := &imageEntry{mod: fi.ModTime(), w: cfg.Width, h: cfg.Height, err: err}
	if err == nil && (cfg.Width == 0 || cfg.Height == 0) {
		e.err = fmt.Errorf("empty image")
	}
	imageCache.m[path] = e
	if e.err != nil {
		return nil
	}
	return e
}

type imageDecodedMsg struct{ path string }

// decodeImages returns a command that decodes every listed image that has a
// header but no pixels yet, or nil when there is nothing to do.
func decodeImages(paths []string) tea.Cmd {
	var todo []string
	imageCache.Lock()
	for _, p := range paths {
		if e, ok := imageCache.m[p]; ok && e.err == nil && e.img == nil && !e.decoding {
			e.decoding = true
			todo = append(todo, p)
		}
	}
	imageCache.Unlock()
	if len(todo) == 0 {
		return nil
	}
	cmds := make([]tea.Cmd, len(todo))
	for i, p := range todo {
		cmds[i] = func() tea.Msg {
			img, err := decodeImageFile(p)
			imageCache.Lock()
			if e, ok := imageCache.m[p]; ok {
				e.decoding = false
				e.img, e.err = img, err
			}
			imageCache.Unlock()
			return imageDecodedMsg{path: p}
		}
	}
	return tea.Batch(cmds...)
}

func decodeImageFile(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	return img, err
}

// imageSlot is an image's place inside an expanded task's rendered markdown:
// its first line and its box in cells.
type imageSlot struct {
	path       string
	line       int
	cols, rows int
}

// imageBox sizes an image of w x h pixels in cells: natural size where it
// fits, shrunk to maxCols wide and maxImageRows tall otherwise.
func imageBox(w, h, maxCols int) (cols, rows int) {
	caps := termCapsNow()
	cw, ch := caps.cellW, caps.cellH
	cols = (w + cw - 1) / cw
	if cols > maxCols {
		cols = maxCols
	}
	if cols < 1 {
		cols = 1
	}
	rows = (cols*cw*h/w + ch - 1) / ch
	if rows > maxImageRows {
		rows = maxImageRows
		cols = rows * ch * w / h / cw
		if cols < 1 {
			cols = 1
		}
	}
	if rows < 1 {
		rows = 1
	}
	return cols, rows
}

// imageSource swaps each standalone local image in details for a slot marker
// paragraph, returning the rewritten details and the image paths by slot
// number. Images that can't be read stay as markdown, so glamour shows their
// alt text and link as before.
func imageSource(t storage.Task) (string, []string) {
	refs := storage.LocalImages(t.Details)
	if len(refs) == 0 {
		return t.Details, nil
	}
	slotPaths := make([]string, len(refs))
	for i, r := range refs {
		if path := storage.ResolveImage(t.Path, r.Dest); imageHeader(path) != nil {
			slotPaths[i] = path
		}
	}
	lines := strings.Split(t.Details, "\n")
	for i := len(refs) - 1; i >= 0; i-- {
		if slotPaths[i] == "" {
			continue
		}
		r := refs[i]
		marker := fmt.Sprintf("%s%d", imageSlotMarker, i)
		lines = append(lines[:r.StartLine], append([]string{marker}, lines[r.EndLine:]...)...)
	}
	return strings.Join(lines, "\n"), slotPaths
}

// placeImageSlots replaces each rendered line holding a slot marker with the
// blank rows its image takes, and returns where each image sits.
func placeImageSlots(rendered string, slotPaths []string, width int) (string, []imageSlot) {
	if len(slotPaths) == 0 || !strings.Contains(rendered, imageSlotMarker) {
		return rendered, nil
	}
	in := strings.Split(rendered, "\n")
	out := make([]string, 0, len(in))
	var slots []imageSlot
	for _, line := range in {
		n, ok := slotNumber(line)
		if !ok || n >= len(slotPaths) || slotPaths[n] == "" {
			out = append(out, line)
			continue
		}
		e := imageHeader(slotPaths[n])
		if e == nil {
			out = append(out, line)
			continue
		}
		cols, rows := imageBox(e.w, e.h, width)
		slots = append(slots, imageSlot{path: slotPaths[n], line: len(out), cols: cols, rows: rows})
		for range rows {
			out = append(out, "")
		}
	}
	return strings.Join(out, "\n"), slots
}

func slotNumber(line string) (int, bool) {
	i := strings.Index(line, imageSlotMarker)
	if i < 0 {
		return 0, false
	}
	n := 0
	digits := 0
	for _, r := range line[i+len(imageSlotMarker):] {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
		digits++
	}
	return n, digits > 0
}

// hasLocalImages reports whether the task's details carry a standalone local
// image, for the collapsed row's marker.
func hasLocalImages(t storage.Task) bool {
	return len(storage.LocalImages(t.Details)) > 0
}

// expandedImages describes the images of the most recently rendered expanded
// row: which task, how far right the markdown starts, and each slot.
var expandedImages struct {
	sync.Mutex
	id, slug string
	x        int
	slots    []imageSlot
}

func setExpandedImages(t storage.Task, x int, slots []imageSlot) {
	expandedImages.Lock()
	defer expandedImages.Unlock()
	expandedImages.id, expandedImages.slug = t.ID, t.ProjectSlug
	expandedImages.x = x
	expandedImages.slots = slots
}

// pendingImagePaths lists the expanded row's images that still need decoding.
func (m Model) pendingImagePaths() []string {
	if m.expandedID == "" {
		return nil
	}
	expandedImages.Lock()
	defer expandedImages.Unlock()
	if expandedImages.id != m.expandedID {
		return nil
	}
	paths := make([]string, 0, len(expandedImages.slots))
	for _, s := range expandedImages.slots {
		paths = append(paths, s.path)
	}
	return paths
}

// viewImages places the expanded task's decoded images on screen, clipped to
// the list area so a scrolled-off picture never covers the header or input.
func (m Model) viewImages() []tea.Image {
	if m.expandedID == "" || m.isPickerMode() || m.mode == modeHelp {
		return nil
	}
	expandedImages.Lock()
	id, slug, x := expandedImages.id, expandedImages.slug, expandedImages.x
	slots := expandedImages.slots
	expandedImages.Unlock()
	if id != m.expandedID || len(slots) == 0 {
		return nil
	}
	if m.globalView && slug != m.expandedSlug {
		return nil
	}

	idx := -1
	for i, t := range m.tasks {
		if t.ID == id && (!m.globalView || t.ProjectSlug == slug) {
			idx = i
			break
		}
	}
	rowCache.Lock()
	heights := make([]int, len(rowCache.rows))
	for i, r := range rowCache.rows {
		heights[i] = strings.Count(r, "\n") + 1
	}
	rowCache.Unlock()
	if idx < 0 || idx >= len(heights) {
		return nil
	}

	listH := m.viewport.Height()
	start := sum(heights[:idx])
	if pad := listH - sum(heights); pad > 0 {
		start += pad
	}
	top := headerHeight - m.viewport.YOffset() + start
	clip := image.Rect(0, headerHeight, m.width, headerHeight+listH)

	var out []tea.Image
	imageCache.Lock()
	defer imageCache.Unlock()
	for _, s := range slots {
		e, ok := imageCache.m[s.path]
		if !ok || e.img == nil {
			continue
		}
		out = append(out, tea.Image{
			Image:  e.img,
			Key:    s.path + "@" + e.mod.String(),
			X:      x,
			Y:      top + s.line,
			Width:  s.cols,
			Height: s.rows,
			Clip:   &clip,
		})
	}
	return out
}
