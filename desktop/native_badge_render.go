package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"
)

var (
	badgeOverlayCache sync.Map
	trayIconCacheOnce sync.Once
	trayLightCleanPNG []byte
	trayDarkCleanPNG  []byte
	trayLightDotPNG   []byte
	trayDarkDotPNG    []byte
)

// renderBadgeOverlayPNG 纯 Go 渲染 48x48 高清抗锯齿红底白字未读角标 PNG（零外部字体依赖）。
func renderBadgeOverlayPNG(label string) ([]byte, error) {
	if label == "" {
		return nil, errors.New("empty badge label")
	}
	if cached, ok := badgeOverlayCache.Load(label); ok {
		return bytes.Clone(cached.([]byte)), nil
	}
	runes := []rune(label)
	glyphs := make([][]string, len(runes))
	for i, r := range runes {
		g, ok := badgeGlyphBitmaps[r]
		if !ok {
			return nil, errors.New("unsupported badge rune")
		}
		glyphs[i] = g
	}

	const outSize = 48
	const hiSize = outSize * 2
	hi := image.NewNRGBA(image.Rect(0, 0, hiSize, hiSize))

	glyphH, gap := 45.0, 0.0
	if len(glyphs) == 2 {
		glyphH, gap = 36.0, 4.4
	} else if len(glyphs) >= 3 {
		glyphH, gap = 28.0, 3.2
	}
	scale := glyphH / float64(badgeGlyphHeight)
	totalW := 0.0
	for i, g := range glyphs {
		if i > 0 {
			totalW += gap
		}
		totalW += float64(len(g[0])) * scale
	}
	startX := (float64(hiSize) - totalW) * 0.5
	startY := (float64(hiSize) - glyphH) * 0.5

	const cx, cy = 47.5, 47.5
	const haloR, fillR = 45.2, 39.8
	for y := 0; y < hiSize; y++ {
		tGrad := float64(y) / float64(hiSize-1)
		redR := 242.0*(1-tGrad) + 216.0*tGrad
		redG := 65.0*(1-tGrad) + 36.0*tGrad
		redB := 53.0*(1-tGrad) + 32.0*tGrad
		for x := 0; x < hiSize; x++ {
			dist := math.Hypot(float64(x)-cx, float64(y)-cy)
			haloA := clamp01(haloR + 0.5 - dist)
			if haloA <= 0 {
				continue
			}
			fillA := clamp01(fillR + 0.5 - dist)
			r := 255.0*(1-fillA) + redR*fillA
			g := 255.0*(1-fillA) + redG*fillA
			b := 255.0*(1-fillA) + redB*fillA
			a := haloA * (0.96*(1-fillA) + 1.0*fillA)

			textA := sampleLabelAlpha(glyphs, scale, gap, startX, startY, float64(x), float64(y)) * fillA
			if textA > 0 {
				r = r*(1-textA) + 255.0*textA
				g = g*(1-textA) + 255.0*textA
				b = b*(1-textA) + 255.0*textA
			}
			hi.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(clamp01(r/255.0) * 255.0)),
				G: uint8(math.Round(clamp01(g/255.0) * 255.0)),
				B: uint8(math.Round(clamp01(b/255.0) * 255.0)),
				A: uint8(math.Round(clamp01(a) * 255.0)),
			})
		}
	}

	out := downsampleImageToSquare(hi, outSize)
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	encoded := buf.Bytes()
	badgeOverlayCache.Store(label, encoded)
	return bytes.Clone(encoded), nil
}

func sampleLabelAlpha(glyphs [][]string, scale, gap, startX, startY, px, py float64) float64 {
	gy := (py-startY)/scale - 0.5
	if gy < -1 || gy > badgeGlyphHeight {
		return 0
	}
	curX := startX
	for _, g := range glyphs {
		gw := float64(len(g[0])) * scale
		if px >= curX-scale && px <= curX+gw+scale {
			gx := (px-curX)/scale - 0.5
			if a := sampleBadgeGlyph(g, gx, gy); a > 0 {
				return a
			}
		}
		curX += gw + gap
	}
	return 0
}

// renderTrayIconWithUnreadDot 将基础品牌 PNG 缩放到 64x64 并在右上角按需叠加高对比未读红点。
func renderTrayIconWithUnreadDot(basePNG []byte, hasUnread bool) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(basePNG))
	if err != nil {
		return nil, err
	}
	const size = 64
	dst := downsampleImageToSquare(src, size)
	if hasUnread {
		const cx, cy = 49.5, 14.5
		const haloR, fillR = 14.2, 10.8
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				dist := math.Hypot(float64(x)-cx, float64(y)-cy)
				overA := clamp01(haloR + 0.6 - dist)
				if overA <= 0 {
					continue
				}
				fillA := clamp01(fillR + 0.6 - dist)
				or := 255.0*(1-fillA) + 239.0*fillA
				og := 255.0*(1-fillA) + 68.0*fillA
				ob := 255.0*(1-fillA) + 68.0*fillA
				dst.SetNRGBA(x, y, blendOverNRGBA(dst.NRGBAAt(x, y), or, og, ob, overA))
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
