package storage

import (
	"net/url"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
)

// ImageRef is a markdown image that stands alone in a top-level paragraph and
// points at a local file. StartLine and EndLine are the 0-based, end-exclusive lines
// of the body the paragraph spans.
type ImageRef struct {
	Alt       string
	Dest      string
	StartLine int
	EndLine   int
}

// LocalImages returns the body's block-level local images in document order.
// Images inline with other text, remote URLs and data URIs are left out: only
// a paragraph holding nothing but one image gets a picture of its own.
func LocalImages(body string) []ImageRef {
	if !strings.Contains(body, "![") {
		return nil
	}
	src := []byte(body)
	doc := mdParser.Parse(src)
	var refs []ImageRef
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || n.Kind() != ast.KindParagraph {
			return ast.WalkContinue, nil
		}
		if n.Parent() == nil || n.Parent().Kind() != ast.KindDocument {
			return ast.WalkSkipChildren, nil
		}
		img := soleImage(src, n)
		if img == nil {
			return ast.WalkSkipChildren, nil
		}
		dest := img.Destination.Value(src)
		if !isLocalDest(dest) {
			return ast.WalkSkipChildren, nil
		}
		para, ok := n.(*ast.Paragraph)
		if !ok || len(para.Source()) == 0 {
			return ast.WalkSkipChildren, nil
		}
		segs := para.Source()
		first, last := segs[0], segs[len(segs)-1]
		refs = append(refs, ImageRef{
			Alt:       strings.TrimSpace(inlineText(src, img)),
			Dest:      dest,
			StartLine: strings.Count(body[:first.Start], "\n"),
			EndLine:   strings.Count(body[:last.Start], "\n") + 1,
		})
		return ast.WalkSkipChildren, nil
	})
	return refs
}

// soleImage returns the paragraph's image when it is the only non-blank inline.
func soleImage(src []byte, p ast.Node) *ast.Image {
	var img *ast.Image
	for c := p.FirstChild(); c != nil; c = c.NextSibling() {
		if i, ok := c.(*ast.Image); ok && img == nil {
			img = i
			continue
		}
		if t, ok := c.(*ast.Text); ok && strings.TrimSpace(string(rawValue(src, t.Value))) == "" {
			continue
		}
		return nil
	}
	return img
}

func isLocalDest(dest string) bool {
	if dest == "" || strings.HasPrefix(dest, "//") || strings.HasPrefix(dest, "data:") {
		return false
	}
	u, err := url.Parse(dest)
	return err == nil && (u.Scheme == "" || u.Scheme == "file")
}

// ResolveImage turns an image destination into a file path, relative
// destinations resolving against the directory of the task file.
func ResolveImage(taskPath, dest string) string {
	if u, err := url.Parse(dest); err == nil {
		if u.Scheme == "file" {
			return fromFileURLPath(u.Path)
		}
		if p, err := url.PathUnescape(dest); err == nil {
			dest = p
		}
	}
	p := filepath.FromSlash(dest)
	// A leading slash is rooted even where filepath.IsAbs wants a drive letter.
	if filepath.IsAbs(p) || strings.HasPrefix(dest, "/") {
		return p
	}
	return filepath.Join(filepath.Dir(taskPath), p)
}

// fromFileURLPath turns a file URL's path into a local one: on Windows
// "/C:/x" names "C:\x".
func fromFileURLPath(p string) string {
	if runtime.GOOS == "windows" && len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}
