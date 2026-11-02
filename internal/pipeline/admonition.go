package pipeline

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

// AdmonitionKind identifies a supported admonition type.
type AdmonitionKind int

// Supported admonition kinds.
const (
	AdmonitionNote AdmonitionKind = iota
	AdmonitionTip
	AdmonitionImportant
	AdmonitionWarning
	AdmonitionCaution
)

// admonitionLabelExpr is the label grammar shared by the alert marker and
// the custom label validator: a letter followed by letters, digits,
// underscores, or hyphens.
const admonitionLabelExpr = `[A-Za-z][A-Za-z0-9_-]*`

// admonitionLabelMaxLength caps custom label length.
const admonitionLabelMaxLength = 64

// admonitionLabelPattern matches a usable custom label.
var admonitionLabelPattern = regexp.MustCompile(`^` + admonitionLabelExpr + `$`)

// kindDefinition holds the canonical label, CSS class, and default title
// of an admonition kind. Index matches the AdmonitionKind value.
type kindDefinition struct {
	name         string
	className    string
	defaultTitle string
	aliases      []string
}

var kindDefinitions = []kindDefinition{
	{name: "note", className: "admonition-note", defaultTitle: "Note", aliases: []string{"info"}},
	{name: "tip", className: "admonition-tip", defaultTitle: "Tip", aliases: []string{"success"}},
	{name: "important", className: "admonition-important", defaultTitle: "Important"},
	{name: "warning", className: "admonition-warning", defaultTitle: "Warning"},
	{name: "caution", className: "admonition-caution", defaultTitle: "Caution", aliases: []string{"danger"}},
}

// reservedAdmonitionClasses lists slugs that must not become a custom type
// class: canonical kinds, aliases, and the structural title class.
var reservedAdmonitionClasses = buildReservedAdmonitionClasses()

func buildReservedAdmonitionClasses() map[string]struct{} {
	reserved := map[string]struct{}{"title": {}}
	for _, def := range kindDefinitions {
		reserved[def.name] = struct{}{}
		for _, alias := range def.aliases {
			reserved[alias] = struct{}{}
		}
	}
	return reserved
}

// kindDefinitionFor returns the definition of a kind, or false when the
// value is outside the canonical range.
func kindDefinitionFor(kind AdmonitionKind) (kindDefinition, bool) {
	if kind < 0 || int(kind) >= len(kindDefinitions) {
		return kindDefinition{}, false
	}
	return kindDefinitions[kind], true
}

// String returns the canonical lowercase label, or an empty string for an
// invalid kind.
func (k AdmonitionKind) String() string {
	def, ok := kindDefinitionFor(k)
	if !ok {
		return ""
	}
	return def.name
}

// ClassName returns the CSS class, or an empty string for an invalid kind.
func (k AdmonitionKind) ClassName() string {
	def, ok := kindDefinitionFor(k)
	if !ok {
		return ""
	}
	return def.className
}

// DefaultTitle returns the fixed English title, or an empty string for an
// invalid kind.
func (k AdmonitionKind) DefaultTitle() string {
	def, ok := kindDefinitionFor(k)
	if !ok {
		return ""
	}
	return def.defaultTitle
}

// parseAdmonitionKind resolves a canonical or aliased label. Comparison is
// case-insensitive. The caller trims surrounding whitespace.
func parseAdmonitionKind(label string) (AdmonitionKind, bool) {
	normalized := strings.ToLower(label)
	for i, def := range kindDefinitions {
		if def.name == normalized {
			return AdmonitionKind(i), true
		}
		for _, alias := range def.aliases {
			if alias == normalized {
				return AdmonitionKind(i), true
			}
		}
	}
	return AdmonitionNote, false
}

// parseAdmonitionLabel resolves a case-insensitive label to a canonical
// kind or a custom label. custom is empty for canonical kinds. ok is false
// when the label is neither known nor valid.
func parseAdmonitionLabel(label string) (AdmonitionKind, string, bool) {
	if kind, ok := parseAdmonitionKind(label); ok {
		return kind, "", true
	}
	if !validAdmonitionLabel(label) {
		return AdmonitionNote, "", false
	}
	return AdmonitionNote, label, true
}

// validAdmonitionLabel reports whether label is a usable custom type name.
func validAdmonitionLabel(label string) bool {
	return len(label) <= admonitionLabelMaxLength && admonitionLabelPattern.MatchString(label)
}

// slugifyAdmonitionLabel lowercases label and collapses runs outside
// [a-z0-9_-] into single '-', dropping leading and trailing separators.
func slugifyAdmonitionLabel(label string) string {
	var b strings.Builder
	b.Grow(len(label))
	pendingDash := false
	for _, r := range strings.ToLower(label) {
		if isAdmonitionLabelRune(r) {
			if pendingDash && b.Len() > 0 {
				b.WriteByte('-')
			}
			pendingDash = false
			b.WriteRune(r)
			continue
		}
		pendingDash = true
	}
	return b.String()
}

// isAdmonitionLabelRune reports whether r survives slugification.
func isAdmonitionLabelRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_'
}

// customClassFor returns the type class of a custom label, mapping empty
// or reserved slugs to the generic fallback.
func customClassFor(label string) string {
	slug := slugifyAdmonitionLabel(label)
	if slug == "" {
		return "admonition-custom"
	}
	if _, reserved := reservedAdmonitionClasses[slug]; reserved {
		return "admonition-custom"
	}
	return "admonition-" + slug
}

// displayLabel returns the default title of a custom label. The caller
// guarantees a non-empty label. First rune upper, rest preserved.
func displayLabel(label string) string {
	runes := []rune(label)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// Admonition is a block node for a note, tip, important, warning, or
// caution, or for a custom label.
type Admonition struct {
	gast.BaseBlock
	Variant AdmonitionKind
	Label   string
	Title   string
}

// KindAdmonition is the node kind of Admonition.
var KindAdmonition = gast.NewNodeKind("Admonition")

// Kind implements gast.Node.Kind.
func (n *Admonition) Kind() gast.NodeKind {
	return KindAdmonition
}

// Dump implements gast.Node.Dump.
func (n *Admonition) Dump(source []byte, level int) {
	gast.DumpHelper(n, source, level, map[string]string{
		"Kind":  n.Variant.String(),
		"Label": n.Label,
		"Title": n.Title,
	}, nil)
}

// TypeClass returns the type CSS class: canonical or custom slug.
func (n *Admonition) TypeClass() string {
	if n.Label != "" {
		return customClassFor(n.Label)
	}
	return n.Variant.ClassName()
}

// DisplayTitle returns the explicit title, the custom default, or the
// canonical default.
func (n *Admonition) DisplayTitle() string {
	if n.Title != "" {
		return n.Title
	}
	if n.Label != "" {
		return displayLabel(n.Label)
	}
	return n.Variant.DefaultTitle()
}

// NewAdmonition returns an Admonition node. An empty title selects the
// default title at render time.
func NewAdmonition(kind AdmonitionKind, title string) *Admonition {
	return &Admonition{Variant: kind, Title: title}
}

// NewCustomAdmonition returns an Admonition node with a custom label. The
// label is slugified at render time and the title stays raw until escaped.
func NewCustomAdmonition(label, title string) *Admonition {
	return &Admonition{Label: label, Title: title}
}

// newAdmonitionForLabel returns the node for a resolved label. custom is
// empty for canonical kinds and wins over kind otherwise.
func newAdmonitionForLabel(kind AdmonitionKind, custom, title string) *Admonition {
	if custom != "" {
		return NewCustomAdmonition(custom, title)
	}
	return NewAdmonition(kind, title)
}

// admonitionHTMLRenderer renders Admonition nodes as semantic HTML boxes.
type admonitionHTMLRenderer struct {
	html.Config
}

// NewAdmonitionHTMLRenderer returns a node renderer for Admonition nodes.
func NewAdmonitionHTMLRenderer(opts ...html.Option) renderer.NodeRenderer {
	r := &admonitionHTMLRenderer{Config: html.NewConfig()}
	for _, opt := range opts {
		opt.SetHTMLOption(&r.Config)
	}
	return r
}

// RegisterFuncs implements renderer.NodeRenderer.
func (r *admonitionHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindAdmonition, r.renderAdmonition)
}

// renderAdmonition writes the admonition box. The title is escaped and is
// never treated as inline Markdown.
func (r *admonitionHTMLRenderer) renderAdmonition(w util.BufWriter, source []byte, n gast.Node, entering bool) (gast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</div>\n")
		return gast.WalkContinue, nil
	}

	node := n.(*Admonition)

	_, _ = w.WriteString(`<div class="admonition `)
	_, _ = w.WriteString(node.TypeClass())
	_, _ = w.WriteString("\" role=\"note\">\n")
	_, _ = w.WriteString(`<p class="admonition-title">`)
	_, _ = w.Write(util.EscapeHTML([]byte(node.DisplayTitle())))
	_, _ = w.WriteString("</p>\n")
	return gast.WalkContinue, nil
}

// AdmonitionExtension adds admonition rendering to Goldmark. Parsers are
// registered separately.
var AdmonitionExtension = &admonitionExtension{}

type admonitionExtension struct{}

// Extend implements goldmark.Extender. Parsing runs before rendering: the
// block parser opens ::: fences, the AST transformer rewrites marked
// blockquotes, then the node renderer draws both as admonition boxes.
func (e *admonitionExtension) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithBlockParsers(util.Prioritized(NewAdmonitionFenceParser(), 100)),
		parser.WithASTTransformers(util.Prioritized(NewAdmonitionQuoteTransformer(), 100)),
	)
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(NewAdmonitionHTMLRenderer(), 500),
	))
}
