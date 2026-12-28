package gmast_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"go.abhg.dev/goldmark/hashtag"

	"github.com/will-wow/larkdown/gmast"
	"github.com/will-wow/larkdown/internal/test"
)

func TestNodeText(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		expected string
	}{
		{
			name:     "heading joins its inline children",
			markdown: "## Hello *world*\n",
			expected: "Hello world",
		},
		{
			name:     "empty heading is empty",
			markdown: "##\n",
			expected: "",
		},
		{
			name:     "paragraph keeps its source markup",
			markdown: "a *b* **c** `d`\n",
			expected: "a *b* **c** `d`",
		},
		{
			name:     "soft line breaks become newlines",
			markdown: "one\ntwo\n",
			expected: "one\ntwo",
		},
		{
			name:     "fenced code block is its contents",
			markdown: "```go\nx := 1\n```\n",
			expected: "x := 1\n",
		},
		{
			name:     "hashtags are kept",
			markdown: "- #tag 2 cups\n",
			expected: "#tag 2 cups",
		},
		{
			name:     "inline html is kept",
			markdown: "a <br> b\n",
			expected: "a <br> b",
		},
	}

	opts := []goldmark.Option{
		goldmark.WithExtensions(extension.GFM, &hashtag.Extender{}),
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree, source := test.TreeFromMd(t, tt.markdown, opts...)

			require.Equal(t, tt.expected, string(gmast.NodeText(tree.FirstChild(), source)))
		})
	}
}

func TestNodeTextTableCell(t *testing.T) {
	tree, source := test.TreeFromMd(
		t,
		`
		| a         | b   |
		| --------- | --- |
		| [[X]]<br> | *y* |
		`,
		goldmark.WithExtensions(extension.GFM),
	)

	table := tree.FirstChild()
	row := table.LastChild()

	cells := []string{}
	gmast.ForEachChild(row, source, func(cell ast.Node, _ int) {
		cells = append(cells, string(gmast.NodeText(cell, source)))
	})

	require.Equal(t, []string{"[[X]]<br>", "y"}, cells)
}
