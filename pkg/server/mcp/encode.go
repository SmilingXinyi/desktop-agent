package mcp

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func imageResult(pngBytes []byte, note string) *mcp.CallToolResult {
	content := []mcp.Content{
		&mcp.ImageContent{
			Data:     pngBytes,
			MIMEType: "image/png",
		},
	}
	if note != "" {
		content = append([]mcp.Content{&mcp.TextContent{Text: note}}, content...)
	}
	return &mcp.CallToolResult{Content: content}
}

func imageBoundsNote(img image.Image) string {
	b := img.Bounds()
	return fmt.Sprintf(", size=%dx%d", b.Dx(), b.Dy())
}
