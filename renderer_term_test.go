package glint

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTerminalRenderer_trailingNewline(t *testing.T) {
	var out bytes.Buffer
	r := &TerminalRenderer{Output: &out, Rows: 24, Cols: 80}
	d := New()
	d.SetRenderer(r)
	d.Append(
		Layout(Text("status")).Row(),
		Layout(Text("multi\nline\nmessage\n")).Row(),
	)
	d.RenderFrame()
	require.Equal(t, "status\nmulti\nline\nmessage", out.String())
}
