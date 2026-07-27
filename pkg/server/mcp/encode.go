package mcp

import (
	"bytes"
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

func imageResult(pngBytes []byte) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.ImageContent{
				Data:     pngBytes,
				MIMEType: "image/png",
			},
		},
	}
}
