package gmast

import (
	"bytes"

	"github.com/yuin/goldmark/ast"
)

// NodeText returns the text value of a node and its descendants.
//
// It replaces goldmark's deprecated [ast.Node.Text], reading the same
// properties that method read. Block nodes report their raw source lines, so
// inline markup inside them is preserved as written.
func NodeText(node ast.Node, source []byte) []byte {
	switch n := node.(type) {
	case *ast.Text:
		return n.Value(source)
	case *ast.String:
		return n.Value
	case *ast.AutoLink:
		return n.Label(source)
	case *ast.RawHTML:
		return n.Segments.Value(source)
	case *ast.HTMLBlock:
		lines := n.Lines().Value(source)
		if n.HasClosure() {
			lines = append(lines, n.ClosureLine.Value(source)...)
		}
		return lines
	case *ast.TextBlock:
		return n.Lines().Value(source)
	case *ast.Paragraph:
		return n.Lines().Value(source)
	case *ast.CodeBlock:
		return n.Lines().Value(source)
	case *ast.FencedCodeBlock:
		return n.Lines().Value(source)
	}

	return childrenText(node, source)
}

// childrenText joins the text of each child, separated by any soft line breaks.
func childrenText(node ast.Node, source []byte) []byte {
	var buf bytes.Buffer

	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		buf.Write(NodeText(child, source))

		if br, ok := child.(interface{ SoftLineBreak() bool }); ok && br.SoftLineBreak() {
			buf.WriteByte('\n')
		}
	}

	return buf.Bytes()
}
