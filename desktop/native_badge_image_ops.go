package main

import (
	"image"
	"image/color"
	"math"
)

func clamp01(v float64) float64 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func blendOverNRGBA(bg color.NRGBA, sr, sg, sb, sa float64) color.NRGBA {
	ba := float64(bg.A) / 255.0
	outA := sa + ba*(1-sa)
	if outA <= 1e-6 {
		return color.NRGBA{}
	}
	r := (sr*sa + float64(bg.R)*ba*(1-sa)) / outA
	g := (sg*sa + float64(bg.G)*ba*(1-sa)) / outA
	b := (sb*sa + float64(bg.B)*ba*(1-sa)) / outA
	return color.NRGBA{
		R: uint8(math.Round(clamp01(r/255.0) * 255.0)),
		G: uint8(math.Round(clamp01(g/255.0) * 255.0)),
		B: uint8(math.Round(clamp01(b/255.0) * 255.0)),
		A: uint8(math.Round(clamp01(outA) * 255.0)),
	}
}

// downsampleImageToSquare 按预乘 Alpha 面积平均将任意图像无黑边缩放到 outSize x outSize 的非预乘 NRGBA。
func downsampleImageToSquare(src image.Image, outSize int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, outSize, outSize))
	if sw <= 0 || sh <= 0 || outSize <= 0 {
		return dst
	}
	for y := 0; y < outSize; y++ {
		sy0 := b.Min.Y + (y*sh)/outSize
		sy1 := b.Min.Y + ((y+1)*sh)/outSize
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < outSize; x++ {
			sx0 := b.Min.X + (x*sw)/outSize
			sx1 := b.Min.X + ((x+1)*sw)/outSize
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var sumPR, sumPG, sumPB, sumA, count float64
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					// image.Image.At().RGBA() 始终返回 [0, 65535] 预乘 Alpha 分量。
					pr, pg, pb, pa := src.At(sx, sy).RGBA()
					sumPR += float64(pr) / 65535.0
					sumPG += float64(pg) / 65535.0
					sumPB += float64(pb) / 65535.0
					sumA += float64(pa) / 65535.0
					count++
				}
			}
			if sumA <= 1e-6 || count <= 0 {
				continue
			}
			outA := clamp01(sumA / count)
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(clamp01(sumPR/sumA) * 255.0)),
				G: uint8(math.Round(clamp01(sumPG/sumA) * 255.0)),
				B: uint8(math.Round(clamp01(sumPB/sumA) * 255.0)),
				A: uint8(math.Round(outA * 255.0)),
			})
		}
	}
	return dst
}

func cachedTrayIconPNG(dark bool, hasUnread bool) []byte {
	trayIconCacheOnce.Do(func() {
		lightSrc := embeddedAppIconPNG
		darkSrc := embeddedAppIconDarkPNG
		if len(darkSrc) == 0 {
			darkSrc = lightSrc
		}
		var err error
		if trayLightCleanPNG, err = renderTrayIconWithUnreadDot(lightSrc, false); err != nil {
			trayLightCleanPNG = lightSrc
		}
		if trayDarkCleanPNG, err = renderTrayIconWithUnreadDot(darkSrc, false); err != nil {
			trayDarkCleanPNG = darkSrc
		}
		if trayLightDotPNG, err = renderTrayIconWithUnreadDot(lightSrc, true); err != nil {
			trayLightDotPNG = trayLightCleanPNG
		}
		if trayDarkDotPNG, err = renderTrayIconWithUnreadDot(darkSrc, true); err != nil {
			trayDarkDotPNG = trayDarkCleanPNG
		}
	})
	if dark {
		if hasUnread {
			return trayDarkDotPNG
		}
		return trayDarkCleanPNG
	}
	if hasUnread {
		return trayLightDotPNG
	}
	return trayLightCleanPNG
}
