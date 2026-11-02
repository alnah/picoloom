package pipeline

import (
	"bytes"
	"strings"

	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const admonitionFenceMinLength = 3

// NewAdmonitionFenceParser returns a block parser for ::: admonition fences.
func NewAdmonitionFenceParser() parser.BlockParser {
	return &admonitionFenceParser{}
}

type admonitionFenceParser struct{}

// Trigger implements parser.BlockParser.
func (b *admonitionFenceParser) Trigger() []byte {
	return []byte{':'}
}

// Open implements parser.BlockParser. A fence opens on a colon run of three
// or more, followed by a space and a known type.
func (b *admonitionFenceParser) Open(parent gast.Node, reader text.Reader, pc parser.Context) (gast.Node, parser.State) {
	line, _ := reader.PeekLine()
	_, pos := util.IndentWidth(line, reader.LineOffset())
	node, ok := parseFenceOpenLine(line, pos)
	if !ok {
		return nil, parser.NoChildren
	}
	return node, parser.NoChildren
}

// Continue implements parser.BlockParser. Only the innermost open fence may
// close, so outer fences keep their content around inner fences. Open
// paragraphs do not block a closing line.
func (b *admonitionFenceParser) Continue(node gast.Node, reader text.Reader, pc parser.Context) parser.State {
	if blocksOpenAfter(node, pc) {
		return parser.Continue | parser.HasChildren
	}

	line, _ := reader.PeekLine()
	w, pos := util.IndentWidth(line, reader.LineOffset())
	if w <= 3 && isFenceCloseLine(line, pos) {
		reader.AdvanceToEOL()
		return parser.Close
	}
	return parser.Continue | parser.HasChildren
}

// blocksOpenAfter reports whether a block opened after node must keep the
// current line. Paragraphs and container blocks do not block a closing
// fence; nested fences and leaf blocks such as code do.
func blocksOpenAfter(node gast.Node, pc parser.Context) bool {
	blocks := pc.OpenedBlocks()
	openAfter := false
	for i := len(blocks) - 1; i >= 0; i-- {
		open := blocks[i].Node
		if open == node {
			break
		}
		if gast.IsParagraph(open) || isContainerBlock(open) {
			continue
		}
		openAfter = true
		break
	}
	return openAfter
}

// isContainerBlock reports whether node is a container whose content can be
// terminated by a closing fence line.
func isContainerBlock(node gast.Node) bool {
	switch node.(type) {
	case *gast.Blockquote, *gast.List, *gast.ListItem:
		return true
	}
	return false
}

// Close implements parser.BlockParser.
func (b *admonitionFenceParser) Close(node gast.Node, reader text.Reader, pc parser.Context) {
}

// CanInterruptParagraph implements parser.BlockParser.
func (b *admonitionFenceParser) CanInterruptParagraph() bool {
	return false
}

// CanAcceptIndentedLine implements parser.BlockParser.
func (b *admonitionFenceParser) CanAcceptIndentedLine() bool {
	return false
}

// parseFenceOpenLine returns the admonition node opened by the line, or
// false when the line is not a valid opening. A space is required between
// the colon run and the type.
func parseFenceOpenLine(line []byte, offset int) (*Admonition, bool) {
	colons := fenceColonRun(line, offset)
	if colons < admonitionFenceMinLength {
		return nil, false
	}

	rest := line[offset+colons:]
	if len(rest) == 0 || (rest[0] != ' ' && rest[0] != '\t') {
		return nil, false
	}
	rest = bytes.TrimSpace(rest)
	if len(rest) == 0 {
		return nil, false
	}

	label := rest
	title := ""
	if idx := bytes.IndexAny(rest, " \t"); idx >= 0 {
		label = rest[:idx]
		title = strings.TrimSpace(string(rest[idx+1:]))
	}
	kind, custom, ok := parseAdmonitionLabel(string(label))
	if !ok {
		return nil, false
	}
	if custom != "" {
		return NewCustomAdmonition(custom, title), true
	}
	return NewAdmonition(kind, title), true
}

// isFenceCloseLine reports whether the line is a closing fence: a colon run
// of three or more followed only by whitespace.
func isFenceCloseLine(line []byte, offset int) bool {
	colons := fenceColonRun(line, offset)
	if colons < admonitionFenceMinLength {
		return false
	}
	return util.IsBlank(line[offset+colons:])
}

// fenceColonRun returns the number of colons starting at offset.
func fenceColonRun(line []byte, offset int) int {
	line = line[offset:]
	colons := 0
	for colons < len(line) && line[colons] == ':' {
		colons++
	}
	return colons
}
