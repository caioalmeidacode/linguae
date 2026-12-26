package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"strings"
)

type pt struct{ x, y float64 }

type box struct {
	center  pt
	half    float64
	cut     float64
	strokes [][]pt
}

const (
	globe    = 61.0
	meridian = 31.0
	line     = 4.6
	orbit    = 85.0
	band     = 10.5
	gap      = 7.0
	pen      = 8.4
)

var (
	center = pt{128, 128}
	arcs   = [][2]float64{{70, 176}, {250, 356}}
	heads  = [][3]pt{
		{{27, 121}, {59, 121}, {43, 146}},
		{{229, 135}, {197, 135}, {213, 110}},
	}
	letter = box{pt{183, 73}, 34, 12, [][]pt{
		{{165, 93}, {183, 53}, {201, 93}},
		{{172, 80}, {194, 80}},
	}}
	kanji = box{pt{73, 183}, 34, 12, [][]pt{
		{{73, 160}, {73, 168}},
		{{53, 171}, {93, 171}},
		{{84, 173}, {74, 190}, {53, 204}},
		{{62, 173}, {72, 190}, {93, 204}},
	}}
	sizes = map[string][]int{
		"assets/linguae.ico":  {16, 20, 24, 32, 40, 48, 64, 96, 128, 256},
		"web/img/favicon.ico": {16, 24, 32, 48, 64},
	}
)

func f(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func over(under, alpha, ink float64) float64 { return under*(1-alpha) + ink*alpha }

func background(p pt) float64 {
	d := math.Hypot((p.x-128)/256, (p.y-89.6)/256) / 0.75
	t := math.Min(1, d)
	g := (28*(1-t) + 5*t) / 255
	if p.x < 3.072 || p.y < 3.072 || p.x > 252.928 || p.y > 252.928 {
		g = over(g, 0.12, 1)
	}
	return g
}

func (b box) contains(p pt, grow float64) bool {
	h := b.half + grow
	dx, dy := p.x-b.center.x, p.y-b.center.y
	if math.Abs(dx) > h || math.Abs(dy) > h {
		return false
	}
	return math.Abs(dx+dy) <= 2*b.half-b.cut+grow*math.Sqrt2
}

func distance(p, a, b pt) float64 {
	vx, vy := b.x-a.x, b.y-a.y
	t := ((p.x-a.x)*vx + (p.y-a.y)*vy) / (vx*vx + vy*vy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(p.x-a.x-t*vx, p.y-a.y-t*vy)
}

func (b box) inked(p pt, width float64) bool {
	for _, s := range b.strokes {
		for i := 1; i < len(s); i++ {
			if distance(p, s[i-1], s[i]) <= width/2 {
				return true
			}
		}
	}
	return false
}

func inside(p pt, t [3]pt) bool {
	side := func(a, b pt) float64 { return (b.x-a.x)*(p.y-a.y) - (b.y-a.y)*(p.x-a.x) }
	a, b, c := side(t[0], t[1]), side(t[1], t[2]), side(t[2], t[0])
	return (a >= 0 && b >= 0 && c >= 0) || (a <= 0 && b <= 0 && c <= 0)
}

func arcInk(p pt) float64 {
	dx, dy := p.x-center.x, center.y-p.y
	if math.Abs(math.Hypot(dx, dy)-orbit) > band/2 {
		return 0
	}
	angle := math.Mod(math.Atan2(dy, dx)*180/math.Pi+360, 360)
	for _, a := range arcs {
		if angle >= a[0] && angle <= a[1] {
			return 0.22 + 0.78*(angle-a[0])/(a[1]-a[0])
		}
	}
	return 0
}

func shade(p pt, width float64) float64 {
	g := background(p)
	d := math.Hypot(p.x-center.x, p.y-center.y)
	if d <= globe+10 {
		g = over(g, 0.08, 1)
	}
	g = over(g, arcInk(p), 1)
	for _, h := range heads {
		if inside(p, h) {
			g = 1
		}
	}
	if d <= globe {
		g = 1
		dx, dy := p.x-center.x, p.y-center.y
		e := math.Hypot(dx/meridian, dy/globe)
		if math.Abs(dx) <= line/2 || math.Abs(dy) <= line/2 || math.Abs(e-1)*meridian <= line/2*math.Hypot(dx/meridian, dy/globe*meridian/globe)/math.Max(e, 0.01) {
			g = 0.64
		}
	}
	for _, b := range []box{letter, kanji} {
		if b.contains(p, gap) {
			g = background(p)
		}
		if b.contains(p, 0) {
			g = 1
			if b.inked(p, width) {
				g = 0.02
			}
		}
	}
	return g
}

func (b box) scaled(to pt, k float64) box {
	out := box{to, b.half * k, b.cut * k, nil}
	for _, s := range b.strokes {
		var line []pt
		for _, p := range s {
			line = append(line, pt{to.x + (p.x-b.center.x)*k, to.y + (p.y-b.center.y)*k})
		}
		out.strokes = append(out.strokes, line)
	}
	return out
}

func shadeSmall(p pt) float64 {
	g := background(p)
	if math.Hypot(p.x-center.x, p.y-center.y) <= 104 {
		g = 0.62
	}
	for _, b := range []box{letter.scaled(pt{182, 74}, 1.72), kanji.scaled(pt{74, 182}, 1.72)} {
		if b.contains(p, 13) {
			g = background(p)
		}
		if b.contains(p, 0) {
			g = 1
			if b.inked(p, 19) {
				g = 0.02
			}
		}
	}
	return g
}

func render(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const ss = 6
	scale := 256 / float64(size)
	draw := func(p pt) float64 { return shade(p, pen) }
	switch {
	case size <= 24:
		draw = shadeSmall
	case size <= 32:
		draw = func(p pt) float64 { return shade(p, pen*1.25) }
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var g float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					g += draw(pt{(float64(x) + (float64(sx)+0.5)/ss) * scale, (float64(y) + (float64(sy)+0.5)/ss) * scale})
				}
			}
			c := uint8(math.Round(math.Min(1, g/(ss*ss)) * 255))
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = c, c, c, 255
		}
	}
	return img
}

func at(angle, r float64) pt {
	s, c := math.Sincos(angle * math.Pi / 180)
	return pt{center.x + r*c, center.y - r*s}
}

func (b box) path(grow float64) string {
	h, c := b.half+grow, b.cut+grow*(2-math.Sqrt2)
	l, t, r, d := b.center.x-h, b.center.y-h, b.center.x+h, b.center.y+h
	return fmt.Sprintf("M%s %sH%sV%sL%s %sH%sV%sZ", f(l+c), f(t), f(r), f(d-c), f(r-c), f(d), f(l), f(t+c))
}

func (b box) svg() string {
	var s strings.Builder
	fmt.Fprintf(&s, `<path d="%s" fill="#fff"/><g fill="none" stroke="#050505" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round">`, b.path(0), f(pen))
	for _, line := range b.strokes {
		s.WriteString(`<path d="M`)
		for i, p := range line {
			if i > 0 {
				s.WriteString("L")
			}
			s.WriteString(f(p.x) + " " + f(p.y))
		}
		s.WriteString(`"/>`)
	}
	s.WriteString("</g>")
	return s.String()
}

func svg() string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" width="256" height="256" shape-rendering="geometricPrecision">` + "\n")
	b.WriteString(`<defs><radialGradient id="g" cx="50%" cy="35%" r="75%"><stop offset="0" stop-color="#1c1c1c"/><stop offset="1" stop-color="#050505"/></radialGradient>` + "\n")
	for i, a := range arcs {
		from, to := at(a[0], orbit), at(a[1], orbit)
		fmt.Fprintf(&b, `<linearGradient id="a%d" gradientUnits="userSpaceOnUse" x1="%s" y1="%s" x2="%s" y2="%s"><stop offset="0" stop-color="#fff" stop-opacity=".22"/><stop offset="1" stop-color="#fff"/></linearGradient>`+"\n",
			i, f(from.x), f(from.y), f(to.x), f(to.y))
	}
	fmt.Fprintf(&b, `<mask id="m"><path d="M0 0H256V256H0Z" fill="#fff"/><path d="%s%s" fill="#000"/></mask></defs>`+"\n", letter.path(gap), kanji.path(gap))
	b.WriteString(`<path d="M0 0H256V256H0Z" fill="url(#g)"/><rect x="1.54" y="1.54" width="252.93" height="252.93" fill="none" stroke="#fff" stroke-opacity=".12" stroke-width="3.07"/>` + "\n")
	fmt.Fprintf(&b, `<g mask="url(#m)"><circle cx="128" cy="128" r="%s" fill="#fff" fill-opacity=".08"/>`, f(globe+10))
	for i, a := range arcs {
		from, to := at(a[0], orbit), at(a[1], orbit)
		fmt.Fprintf(&b, `<path d="M%s %sA%s %s 0 0 0 %s %s" fill="none" stroke="url(#a%d)" stroke-width="%s"/>`,
			f(from.x), f(from.y), f(orbit), f(orbit), f(to.x), f(to.y), i, f(band))
	}
	for _, h := range heads {
		fmt.Fprintf(&b, `<path d="M%s %sL%s %sL%s %sZ" fill="#fff"/>`, f(h[0].x), f(h[0].y), f(h[1].x), f(h[1].y), f(h[2].x), f(h[2].y))
	}
	fmt.Fprintf(&b, `<circle cx="128" cy="128" r="%s" fill="#fff"/><g fill="none" stroke="#000" stroke-opacity=".36" stroke-width="%s"><path d="M128 %sV%sM%s 128H%s"/><ellipse cx="128" cy="128" rx="%s" ry="%s"/></g></g>`+"\n",
		f(globe), f(line), f(128-globe), f(128+globe), f(128-globe), f(128+globe), f(meridian), f(globe-line/2))
	b.WriteString(letter.svg() + "\n" + kanji.svg() + "\n</svg>\n")
	return b.String()
}

func pngBytes(img image.Image) []byte {
	var b bytes.Buffer
	(&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, img)
	return b.Bytes()
}

func ico(sizes []int) []byte {
	var head, body bytes.Buffer
	binary.Write(&head, binary.LittleEndian, []uint16{0, 1, uint16(len(sizes))})
	off := 6 + 16*len(sizes)
	for _, s := range sizes {
		data := pngBytes(render(s))
		dim := uint8(s)
		if s >= 256 {
			dim = 0
		}
		head.Write([]byte{dim, dim, 0, 0})
		binary.Write(&head, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&head, binary.LittleEndian, []uint32{uint32(len(data)), uint32(off)})
		off += len(data)
		body.Write(data)
	}
	return append(head.Bytes(), body.Bytes()...)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	must(os.WriteFile("assets/icon.svg", []byte(svg()), 0o644))
	for name, list := range sizes {
		must(os.WriteFile(name, ico(list), 0o644))
	}
	for _, s := range []int{16, 32, 48, 96, 256} {
		must(os.WriteFile(fmt.Sprintf("web/img/icon-%d.png", s), pngBytes(render(s)), 0o644))
	}
	fmt.Println("icon: assets/icon.svg, assets/linguae.ico, web/img")
}
