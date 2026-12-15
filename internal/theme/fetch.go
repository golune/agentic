package theme

// The 3D relief renderer in this file is a Go adaptation of areofyl/fetch
// (https://github.com/areofyl/fetch), specifically fetch.c. Copyright (c) 2026
// areofyl. ISC License. See LICENSE, NOTICE and docs/themes.md.
//
// The port keeps the heightmap, extruded point cloud, perspective projection,
// z-buffer, Blinn-Phong lighting and sub-cell shading model, and renders into
// terminal cells instead of writing a full-screen frame.

import (
	"image/color"
	"math"
)

type fetchPoint struct {
	x, y, z    float32
	nx, ny, nz float32
	side       bool
}

type fetchModel struct {
	points  []fetchPoint
	subRows int
	subCols int
	ramp    []rune
	mode    string
	light   [3]float64
	half    [3]float64
	spinX   bool
	spinY   bool
	spinZ   bool
	speed   float64
	size    float64
	radius  float64
}

// FetchCell is one rendered terminal cell.
type FetchCell struct {
	Glyph string
	Color color.Color
}

var quadrantGlyphs = [16]string{" ", "▘", "▝", "▀", "▖", "▌", "▞", "▛", "▗", "▚", "▐", "▜", "▄", "▙", "▟", "█"}

func charWeight(r rune) float32 {
	switch r {
	case 'M':
		return 1
	case 'N':
		return .88
	case 'm':
		return .76
	case 'd':
		return .66
	case 'h', 'b':
		return .56
	case 'y':
		return .46
	case 'o', 'n':
		return .38
	case 's':
		return .30
	case '+', '=':
		return .22
	case ':':
		return .18
	case '-':
		return .14
	case '/':
		return .12
	case '.', '`':
		return .09
	case '\'':
		return .06
	case ' ':
		return 0
	case '█':
		return 1
	case '▓':
		return .75
	case '▒':
		return .50
	case '░':
		return .25
	case '▀', '▄', '▌', '▐':
		return .50
	case '▛', '▜', '▙', '▟':
		return .75
	case '▖', '▗', '▘', '▝':
		return .25
	}
	switch {
	case r >= 'A' && r <= 'Z':
		return .80
	case r >= 'a' && r <= 'z':
		return .50
	case r >= '0' && r <= '9':
		return .40
	case r >= 0x2500 && r <= 0x257F:
		return .20
	case r >= 0x2800 && r <= 0x28FF:
		dots := 0
		for n := r - 0x2800; n != 0; n >>= 1 {
			dots += int(n & 1)
		}
		return float32(dots) / 8
	}
	return .15
}

func fetchLight(name string) [3]float64 {
	switch name {
	case "top-right":
		return [3]float64{-.41, .82, -.41}
	case "top":
		return [3]float64{0, .89, -.45}
	case "left":
		return [3]float64{.82, .41, -.41}
	case "right":
		return [3]float64{-.82, .41, -.41}
	case "front":
		return [3]float64{0, 0, -1}
	case "bottom-left":
		return [3]float64{.41, -.82, -.41}
	case "bottom-right":
		return [3]float64{-.41, -.82, -.41}
	default:
		return [3]float64{.4082, .8165, -.4082}
	}
}

func buildFetch(a *Artwork) *fetchModel {
	m := &fetchModel{mode: a.ShadingMode, speed: a.Speed, size: a.Size}
	if m.mode == "" {
		m.mode = "ascii"
	}
	if m.speed == 0 {
		m.speed = 1
	}
	if m.size == 0 {
		m.size = 1
	}
	// Default spin is XY, matching fetch.
	spin := a.Spin
	if spin == "" {
		spin = "xy"
	}
	m.spinX = stringContains(spin, 'x')
	m.spinY = stringContains(spin, 'y')
	m.spinZ = stringContains(spin, 'z')
	m.light = fetchLight(a.Light)
	hx, hy, hz := m.light[0], m.light[1], m.light[2]-1
	if l := math.Sqrt(hx*hx + hy*hy + hz*hz); l > 0 {
		m.half = [3]float64{hx / l, hy / l, hz / l}
	}
	switch m.mode {
	case "blocks":
		m.subCols, m.subRows = 2, 2
	default:
		if m.mode == "sextants" {
			m.subCols, m.subRows = 2, 3
		} else {
			m.subCols, m.subRows = 1, 1
		}
	}
	if a.Shading != "" {
		m.ramp = []rune(a.Shading)
	} else if m.mode == "ascii" {
		m.ramp = []rune(".,-~:;=!*#$@")
	} else {
		m.ramp = []rune("░▒▓█")
	}
	if len(m.ramp) == 0 {
		m.ramp = []rune(".")
	}

	rows := len(a.Logo)
	cols := 0
	for _, line := range a.Logo {
		cols = max(cols, len([]rune(line)))
	}
	if rows == 0 || cols == 0 {
		return m
	}
	const sx, sy = .07, .14
	hmap := make([][]float32, rows)
	for r := range rows {
		hmap[r] = make([]float32, cols)
		runes := []rune(a.Logo[r])
		for c := 0; c < len(runes) && c < cols; c++ {
			hmap[r][c] = charWeight(runes[c])
		}
	}
	// Auto-scale depth for low-variance logos, as fetch does.
	depth := a.Depth
	if depth == 0 {
		depth = 1
	}
	var sum, sum2 float64
	var count int
	for r := range rows {
		for c := range cols {
			if h := hmap[r][c]; h > 0 {
				sum += float64(h)
				sum2 += float64(h * h)
				count++
			}
		}
	}
	if count > 0 {
		mean := sum / float64(count)
		variance := sum2/float64(count) - mean*mean
		stddev := math.Sqrt(max(0, variance))
		if stddev < .25 {
			depth *= 1 + 2*(.25-stddev)/.25
		}
	}
	zmax := .18 * depth
	gnx, gny, gnz := make([][]float32, rows), make([][]float32, rows), make([][]float32, rows)
	for r := range rows {
		gnx[r] = make([]float32, cols)
		gny[r] = make([]float32, cols)
		gnz[r] = make([]float32, cols)
	}
	for r := range rows {
		for c := range cols {
			if hmap[r][c] <= 0 {
				gnz[r][c] = 1
				continue
			}
			var dhdx, dhdy float32
			if c > 0 && c < cols-1 {
				dhdx = (hmap[r][c+1] - hmap[r][c-1]) * .5
			} else if c == 0 && cols > 1 {
				dhdx = hmap[r][1] - hmap[r][0]
			} else if c > 0 {
				dhdx = hmap[r][c] - hmap[r][c-1]
			}
			if r > 0 && r < rows-1 {
				dhdy = (hmap[r+1][c] - hmap[r-1][c]) * .5
			} else if r == 0 && rows > 1 {
				dhdy = hmap[1][c] - hmap[0][c]
			} else if r > 0 {
				dhdy = hmap[r][c] - hmap[r-1][c]
			}
			dhdx /= sx
			dhdy /= sy
			nnx, nny, nnz := -dhdx, dhdy, float32(1)
			l := math.Sqrt(float64(nnx*nnx + nny*nny + nnz*nnz))
			gnx[r][c], gny[r][c], gnz[r][c] = nnx/float32(l), nny/float32(l), nnz/float32(l)
		}
	}

	cx := float32(cols-1) * .5
	cy := float32(rows-1) * .5
	layersAll := max(6, int(6*m.size))
	subdiv := max(m.subRows, min(4, int(math.Round(m.size*float64(m.subRows)))))
	points := make([]fetchPoint, 0, rows*cols*layersAll)
	for row := range rows {
		for col := range cols {
			h := hmap[row][col]
			if h <= 0 {
				continue
			}
			for sr := range subdiv {
				for sc := range subdiv {
					frow := float32(row) + float32(sr)/float32(subdiv)
					fcol := float32(col) + float32(sc)/float32(subdiv)
					ih := h
					if sr > 0 || sc > 0 {
						fr, fc := float32(sr)/float32(subdiv), float32(sc)/float32(subdiv)
						nr, nc := row, col
						if sr > 0 {
							nr = min(row+1, rows-1)
						}
						if sc > 0 {
							nc = min(col+1, cols-1)
						}
						h00, h10 := hmap[row][col], hmap[nr][col]
						h01, h11 := hmap[row][nc], hmap[nr][nc]
						ih = h00*(1-fr)*(1-fc) + h10*fr*(1-fc) + h01*(1-fr)*fc + h11*fr*fc
						if ih <= 0 {
							continue
						}
					}
					ox := (fcol - cx) * sx
					oy := (cy - frow) * sy
					zr := ih * float32(zmax)
					isEdge := false
					for dr := -1; dr <= 1 && !isEdge; dr++ {
						for dc := -1; dc <= 1; dc++ {
							if dr == 0 && dc == 0 {
								continue
							}
							nr, nc := row+dr, col+dc
							var nh float32
							if nr >= 0 && nr < rows && nc >= 0 && nc < cols {
								nh = hmap[nr][nc]
							}
							if nh <= 0 {
								isEdge = true
								break
							}
						}
					}
					layers := layersAll
					if isEdge && !a.SolidEdges || ih < .15 {
						layers = 2
					}
					for k := range layers {
						t := float32(k)/float32(layers-1) - .5
						p := fetchPoint{x: ox, y: oy, z: t * 2 * zr, side: !(k == 0 || k == layers-1)}
						switch k {
						case 0:
							p.nx, p.ny, p.nz = gnx[row][col], gny[row][col], -gnz[row][col]
						case layers - 1:
							p.nx, p.ny, p.nz = gnx[row][col], gny[row][col], gnz[row][col]
						default:
							var ex, ey float32
							for dr := -1; dr <= 1; dr++ {
								for dc := -1; dc <= 1; dc++ {
									if dr == 0 && dc == 0 {
										continue
									}
									nr, nc := row+dr, col+dc
									var nh float32
									if nr >= 0 && nr < rows && nc >= 0 && nc < cols {
										nh = hmap[nr][nc]
									}
									if nh < h {
										ex += float32(dc)
										ey += float32(-dr)
									}
								}
							}
							if el := float32(math.Sqrt(float64(ex*ex + ey*ey))); el > 1e-6 {
								ex, ey = ex/el, ey/el
							}
							tn := (float32(k)/float32(layers-1))*2 - 1
							side := float32(math.Sqrt(float64(max(0, 1-tn*tn))))
							p.nx, p.ny, p.nz = ex*side, ey*side, tn
						}
						points = append(points, p)
					}
				}
			}
		}
	}
	m.points = points
	for _, p := range points {
		x, y, z := float64(p.x), float64(p.y), float64(p.z)
		if r := math.Sqrt(x*x + y*y + z*z); r > m.radius {
			m.radius = r
		}
	}
	return m
}

func stringContains(s string, r rune) bool {
	for _, x := range s {
		if x == r {
			return true
		}
	}
	return false
}

func sextantGlyph(mask int) string {
	if mask == 0 {
		return " "
	}
	if mask == 63 {
		return "█"
	}
	if mask == 21 {
		return "▌"
	}
	if mask == 42 {
		return "▐"
	}
	cp := 0x1FB00 + mask - 1
	if mask > 21 {
		cp--
	}
	if mask > 42 {
		cp--
	}
	return string(rune(cp))
}

func multiplyColor(c color.Color, factor float64) color.Color {
	if c == nil {
		return nil
	}
	r, g, b, a := c.RGBA()
	factor = max(0, factor)
	return color.RGBA{
		uint8(min(255, float64(r)*factor/257)),
		uint8(min(255, float64(g)*factor/257)),
		uint8(min(255, float64(b)*factor/257)),
		uint8(a >> 8),
	}
}

// RenderFetch renders the animated 3D logo at the requested cell size. It
// returns height rows of width cells. Empty cells have an empty Glyph.
func (a *Artwork) RenderFetch(seconds float64, width, height int) [][]FetchCell {
	out := make([][]FetchCell, max(0, height))
	for y := range out {
		out[y] = make([]FetchCell, max(0, width))
	}
	if a == nil || width < 8 || height < 5 {
		return out
	}
	model := a.fetch
	if model == nil {
		model = buildFetch(a)
	}
	if len(model.points) == 0 {
		return out
	}
	subCols, subRows := model.subCols, model.subRows
	sw, sh := width*subCols, height*subRows
	zbuf := make([]float32, sw*sh)
	lumbuf := make([]float32, sw*sh)
	colorbuf := make([]uint8, sw*sh) // 0 inner, 1 outer

	aRot, bRot, cRot := 0.0, 0.0, 0.0
	if model.spinX {
		aRot = seconds * .70 * model.speed
	}
	if model.spinY {
		bRot = seconds * 1.05 * model.speed
	}
	if model.spinZ {
		cRot = seconds * .90 * model.speed
	}
	cA, sA := math.Cos(aRot), math.Sin(aRot)
	cB, sB := math.Cos(bRot), math.Sin(bRot)
	cC, sC := math.Cos(cRot), math.Sin(cRot)
	const k2 = 5.5
	// Fit the projected relief into the requested art slot. The upstream
	// 37/36 projection constant with K2=5.5 only filled about a quarter of a
	// vocaloid-sized slot, so the icon stayed small and looked unchanged as
	// the terminal resized. Bound every rotated point by the cloud radius,
	// fit width/height with a margin, then apply the theme size multiplier.
	k1 := 37.0 * float64(height) / 36.0
	if r := model.radius; r > 0 {
		fitW := float64(width) * .90 * k2 / (4 * r)
		fitH := float64(height) * .90 * k2 / (2 * r)
		k1 = math.Min(fitW, fitH)
	}
	k1 *= model.size
	k1x2 := k1 * 2
	halfAw := float64(width) * .5
	yCenter := float64(height) * .5
	lx, ly, lz := model.light[0], model.light[1], model.light[2]
	hlx, hly, hlz := model.half[0], model.half[1], model.half[2]

	for _, pt := range model.points {
		px, py, pz := float64(pt.x), float64(pt.y), float64(pt.z)
		nx, ny, nz := float64(pt.nx), float64(pt.ny), float64(pt.nz)
		y1 := py*cA - pz*sA
		z1 := py*sA + pz*cA
		x2 := px*cB + z1*sB
		z2 := -px*sB + z1*cB
		y2 := y1
		x3 := x2*cC - y2*sC
		y3 := x2*sC + y2*cC

		ny1 := ny*cA - nz*sA
		nz1 := ny*sA + nz*cA
		nx2 := nx*cB + nz1*sB
		nz2 := -nx*sB + nz1*cB
		ny2 := ny1
		nx3 := nx2*cC - ny2*sC
		ny3 := nx2*sC + ny2*cC

		zc := z2 + k2
		if zc < .1 {
			continue
		}
		oo := 1 / zc
		xs := int((halfAw + k1x2*x3*oo) * float64(subCols))
		ys := int((yCenter - k1*y3*oo) * float64(subRows))
		if xs < 0 || xs >= sw || ys < 0 || ys >= sh {
			continue
		}
		idx := ys*sw + xs
		if float32(oo) <= zbuf[idx] {
			continue
		}
		diff := nx3*lx + ny3*ly + nz2*lz
		if diff < 0 {
			diff = 0
		}
		specDot := nx3*hlx + ny3*hly + nz2*hlz
		if specDot < 0 {
			specDot = 0
		}
		spec := specDot * specDot
		spec = spec * spec
		spec = spec * spec
		l := .08 + .62*diff + .30*spec
		if l > 1 {
			l = 1
		}
		zbuf[idx] = float32(oo)
		lumbuf[idx] = float32(l)
		if pt.side {
			colorbuf[idx] = 1
		} else {
			colorbuf[idx] = 0
		}
	}

	rampMax := float64(len(model.ramp) - 1)
	total := subRows * subCols
	for row := range height {
		for col := range width {
			mask, n := 0, 0
			var lsum float64
			var best, bestColor float32
			bit := 0
			for sr := range subRows {
				for sc := range subCols {
					x, y := col*subCols+sc, row*subRows+sr
					z := zbuf[y*sw+x]
					if z > 0 {
						mask |= 1 << bit
						lsum += float64(lumbuf[y*sw+x])
						n++
						if z >= best {
							best = z
							bestColor = float32(colorbuf[y*sw+x])
						}
					}
					bit++
				}
			}
			if n == 0 {
				continue
			}
			coverage := float64(n) / float64(total)
			ink := lsum / float64(n) * coverage
			ci := int(ink*rampMax + .5)
			ci = max(0, min(len(model.ramp)-1, ci))
			glyph := string(model.ramp[ci])
			if mask != (1<<total)-1 && math.Abs(coverage-ink) <= math.Abs((float64(ci)+1)/float64(len(model.ramp))-ink) {
				if subRows == 3 {
					// Reorder our row-major 2x3 mask to fetch's mask layout:
					// bit 0 top-left, 1 top-right, 2 mid-left, 3 mid-right,
					// 4 bottom-left, 5 bottom-right. The loop already emits
					// that order, so the sextant table applies directly.
					glyph = sextantGlyph(mask)
				} else {
					glyph = quadrantGlyphs[mask&15]
				}
			}
			if glyph == " " {
				continue
			}
			var base color.Color
			if len(a.Colors) > 0 {
				// Colorize the logo with a horizontal gradient from the top
				// left to the bottom right of the art slot.
				pos := (float64(col) + .5) / float64(width)
				if height > 1 {
					pos = .78*pos + .22*(float64(row)+.5)/float64(height)
				}
				base = gradientColor(a.Colors, pos)
			} else if bestColor > .5 {
				base = a.Outer
			} else {
				base = a.Inner
			}
			brightness := .68 + .38*(lsum/float64(n))
			out[row][col] = FetchCell{Glyph: glyph, Color: multiplyColor(base, brightness)}
		}
	}
	return out
}
