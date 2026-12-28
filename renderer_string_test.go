package glint

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStringRenderer(t *testing.T) {
	require := require.New(t)

	r := &StringRenderer{}
	d := New()
	d.SetRenderer(r)
	d.Append(Text("hello\nworld"))

	d.RenderFrame()
	require.Equal("hello\nworld", r.Builder.String())

	// Second render should clear and rewrite
	d.RenderFrame()
	require.Equal("hello\nworld", r.Builder.String())
}

func TestStringRenderer_blankText(t *testing.T) {
	require := require.New(t)

	r := &StringRenderer{}
	d := New()
	d.SetRenderer(r)
	d.Append(Text(""))
	d.Append(Text("hello"))

	d.RenderFrame()
	require.Equal("\nhello", r.Builder.String())
}

func TestStringRenderer_trailingNewline(t *testing.T) {
	r := &StringRenderer{}
	d := New()
	d.SetRenderer(r)
	d.Append(
		Layout(Text("status")).Row(),
		Layout(Text("multi\nline\nmessage\n")).Row(),
		Text("next\n\n"),
	)

	d.RenderFrame()
	require.Equal(t, "status\nmulti\nline\nmessage\nnext\n", r.Builder.String())
}
