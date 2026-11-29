package links

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	qrDefaultScale = 6
	qrMinScale     = 1
	qrMaxScale     = 16
)

// QRPayload is what the code points at: the configured public origin plus the
// slug. It never uses the request host, so a spoofed Host header cannot poison
// a downloaded code.
func QRPayload(baseURL, slug string) string {
	return strings.TrimRight(baseURL, "/") + "/" + slug
}

// parseQRScale clamps the query value. The number is cosmetic, so a bad one
// falls back to the default instead of failing the request.
func parseQRScale(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < qrMinScale || n > qrMaxScale {
		return qrDefaultScale
	}
	return n
}

// writeQRSVG renders the code as one SVG path of horizontal runs. The library's
// bitmap already carries a four-module quiet zone, and true means a light
// module, so dark runs are the false ones.
func writeQRSVG(w io.Writer, content string, scale int) error {
	code, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("links: encode qr: %w", err)
	}

	bitmap := code.Bitmap()
	modules := len(bitmap)
	dim := modules * scale

	var b strings.Builder
	fmt.Fprintf(&b,
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" shape-rendering="crispEdges" role="img">`,
		dim, dim, dim, dim)
	b.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	b.WriteString(`<path fill="#000000" d="`)

	for y, row := range bitmap {
		for x := 0; x < modules; {
			if row[x] {
				x++
				continue
			}
			start := x
			for x < modules && !row[x] {
				x++
			}
			width := (x - start) * scale
			fmt.Fprintf(&b, "M%d %dh%dv%dh-%dz", start*scale, y*scale, width, scale, width)
		}
	}

	b.WriteString(`"/></svg>`)
	_, err = io.WriteString(w, b.String())
	return err
}
