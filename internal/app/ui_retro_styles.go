package app

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
	"mygo-music/internal/player"
)

func (a *app) playerMotion(c *ui.Context, box ui.Element, key string, target float32, dur time.Duration) float32 {
	if c.Preferences().ReduceMotion {
		return box.Jump(key, target)
	}
	return box.AnimateTo(key, target, ui.Animation{Spring: ui.SpringOptions{Duration: dur, Bounce: 0.08}})
}

// styleLevels returns real audio spectrum bands while playing, or a smooth
// time-indexed musical wave when a remote source or test harness holds playback
// without decoded PCM frames. Returns zeros while paused.
func (a *app) styleLevels(playing bool) [player.Bands]float32 {
	var out [player.Bands]float32
	if !playing {
		return out
	}
	if lv, ok := a.pl.Levels(); ok {
		return lv
	}
	t := a.pl.Position().Seconds()
	for i := range player.Bands {
		f := float64(i)
		w1 := 0.5 + 0.5*math.Sin(t*3.2+f*0.48)
		w2 := 0.5 + 0.5*math.Sin(t*5.4-f*0.31)
		w3 := 0.5 + 0.5*math.Cos(t*1.9+f*0.77)
		shape := 1.0 - 0.38*float64(i)/float64(player.Bands)
		v := (0.28 + 0.52*(0.52*w1+0.30*w2+0.18*w3)) * shape
		out[i] = clamp01(float32(v))
	}
	return out
}

func avgBands(levels [player.Bands]float32, from, to int) float32 {
	if from < 0 {
		from = 0
	}
	if to > len(levels) {
		to = len(levels)
	}
	if to <= from {
		return 0
	}
	var sum float32
	for i := from; i < to; i++ {
		sum += levels[i]
	}
	return sum / float32(to-from)
}

func formatClock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds())
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

func trackDuration(a *app, tr *music.Track) time.Duration {
	if d := a.pl.Duration(); d > 0 {
		return d
	}
	if tr != nil && tr.Length() > 0 {
		return tr.Length()
	}
	return 0
}

func drawCoverFallback(p *ui.Painter, box ui.Rect, radius float32, tint ui.Color) {
	p.FillGradient(box, ui.LinearGradient{
		Angle: 145,
		Oklab: true,
		From:  tint.Mix(white, 0.14),
		To:    tint.Mix(black, 0.58),
	}, radius)
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	r1 := min(box.W, box.H) * 0.24
	p.Stroke(circle(cx, cy, r1), white.Alpha(0.22), r1, max(1, min(box.W, box.H)*0.012))
	p.Fill(circle(cx, cy, r1*0.26), white.Alpha(0.28), r1*0.26)
}

// crystalCD renders a translucent crystal acrylic jewel case with a holographic
// optical disc sliding gracefully out and spinning during playback.
func (a *app) crystalCD(c *ui.Context, _ *music.Track, art *artwork, size float32, tint ui.Color) {
	bmp := bitmap(art)
	on := float32(0)
	if a.pl.Playing() {
		on = 1
	}
	stage := ui.Box(c.Key("crystal-cd")).Fill()
	open := clamp01(a.playerMotion(c, stage, "cd-open", on, 820*time.Millisecond))

	stage.Draw(func(p *ui.Painter, r ui.Rect) {
		s := r.W
		spin := a.spinning(p, 140)

		caseW, caseH := s*0.72, s*0.72
		caseX := r.X + lerp(s*0.09, s*0.025, open)
		caseY := r.Y + (s-caseH)/2
		caseRect := ui.Rect{X: caseX, Y: caseY, W: caseW, H: caseH}
		caseR := s * 0.032

		discR := s * 0.335
		discCX := r.X + lerp(s*0.56, s*0.64, open)
		discCY := r.Y + s*0.5

		// Grounded ambient shadow under the emerging disc.
		p.FillRadialGradient(circle(discCX+s*0.01, discCY+s*0.035, discR*1.12), ui.RadialGradient{Stops: []ui.GradientStop{
			{Color: black.Alpha(0.48), At: 0.0},
			{Color: black.Alpha(0.24), At: 0.62},
			{Color: black.Alpha(0), At: 1.0},
		}}, discR*1.12)

		// Spinning silver optical base and printed center disc artwork.
		p.Transform(ui.Rotation(spin), discCX, discCY, func() {
			p.FillRadialGradient(circle(discCX, discCY, discR), ui.RadialGradient{
				Center: ui.Point{X: 0.38, Y: 0.35},
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#eef1f7"), At: 0},
					{Color: ui.Hex("#a6aebc"), At: 0.55},
					{Color: ui.Hex("#788090"), At: 0.85},
					{Color: ui.Hex("#d4dae4"), At: 1},
				},
			}, discR)

			// Artwork printed across the optical disc body, leaving an outer mirror track band.
			artR := discR * 0.80
			p.Clip(circle(discCX, discCY, artR), artR, func() {
				if bmp != nil {
					p.Image(bmp, circle(discCX, discCY, artR), ui.Cover)
				} else {
					drawCoverFallback(p, circle(discCX, discCY, artR), artR, tint)
				}
				// Soft metallic rim blend on the printed surface edge.
				p.FillRadialGradient(circle(discCX, discCY, artR), ui.RadialGradient{Stops: []ui.GradientStop{
					{Color: black.Alpha(0), At: 0.72},
					{Color: ui.RGBA(210, 218, 232, 0.35), At: 1},
				}}, artR)
			})
		})

		// Fixed holographic diffraction rainbow anchored to the studio light angle.
		p.Clip(circle(discCX, discCY, discR*0.985), discR*0.985, func() {
			p.FillConicGradient(circle(discCX, discCY, discR*0.985), ui.ConicGradient{
				Angle: 28,
				Stops: []ui.GradientStop{
					{Color: ui.RGBA(105, 240, 255, 0.30), At: 0.00},
					{Color: ui.RGBA(125, 115, 255, 0.34), At: 0.12},
					{Color: ui.RGBA(255, 110, 200, 0.30), At: 0.24},
					{Color: ui.RGBA(255, 225, 145, 0.20), At: 0.36},
					{Color: ui.RGBA(255, 255, 255, 0.04), At: 0.48},
					{Color: ui.RGBA(85, 245, 210, 0.32), At: 0.62},
					{Color: ui.RGBA(140, 150, 255, 0.34), At: 0.76},
					{Color: ui.RGBA(255, 140, 210, 0.28), At: 0.88},
					{Color: ui.RGBA(105, 240, 255, 0.30), At: 1.00},
				},
			}, discR*0.985)
			// Dual specular bow-tie shimmer across the optical data grooves.
			p.FillConicGradient(circle(discCX, discCY, discR*0.985), ui.ConicGradient{
				Angle: -42,
				Stops: []ui.GradientStop{
					{Color: white.Alpha(0.26), At: 0.00},
					{Color: white.Alpha(0), At: 0.12},
					{Color: white.Alpha(0), At: 0.42},
					{Color: white.Alpha(0.20), At: 0.50},
					{Color: white.Alpha(0), At: 0.62},
					{Color: white.Alpha(0.26), At: 1.00},
				},
			}, discR*0.985)
		})

		// Precision concentric optical track rings.
		for _, factor := range []float32{0.97, 0.90, 0.84, 0.79, 0.39} {
			rr := discR * factor
			p.Stroke(circle(discCX, discCY, rr), white.Alpha(0.24), rr, max(0.6, s*0.0022))
		}
		p.Stroke(circle(discCX, discCY, discR*0.995), white.Alpha(0.36), discR*0.995, max(0.8, s*0.003))

		// Frosted polycarbonate clamping ring and recessed dark spindle hole.
		clampR := discR * 0.335
		p.FillRadialGradient(circle(discCX, discCY, clampR), ui.RadialGradient{Stops: []ui.GradientStop{
			{Color: ui.RGBA(230, 236, 245, 0.72), At: 0},
			{Color: ui.RGBA(190, 198, 212, 0.46), At: 0.72},
			{Color: ui.RGBA(255, 255, 255, 0.25), At: 1},
		}}, clampR)
		p.Stroke(circle(discCX, discCY, clampR), white.Alpha(0.50), clampR, max(0.75, s*0.0025))
		p.Stroke(circle(discCX, discCY, discR*0.21), black.Alpha(0.32), discR*0.21, max(0.75, s*0.003))

		holeR := discR * 0.135
		p.Fill(circle(discCX, discCY, holeR), ui.RGBA(14, 15, 20, 0.92), holeR)
		p.Stroke(circle(discCX, discCY, holeR), white.Alpha(0.35), holeR, max(0.75, s*0.003))

		// Crystal acrylic jewel case resting over the left side of the disc.
		p.Shadow(caseRect, caseR, 0, s*0.045, s*0.08, -s*0.015, ui.RGBA(0, 0, 0, 0.65))
		p.Clip(caseRect, caseR, func() {
			spineW := caseW * 0.082
			if bmp != nil {
				p.Image(bmp, caseRect, ui.Cover)
			} else {
				drawCoverFallback(p, caseRect, 0, tint)
			}

			// Frosted ribbed left acrylic spine overlaying the album edge.
			spineRect := ui.Rect{X: caseX, Y: caseY, W: spineW, H: caseH}
			p.FillGradient(spineRect, ui.LinearGradient{
				Angle: 90,
				From:  ui.RGBA(225, 232, 244, 0.36),
				To:    ui.RGBA(32, 36, 46, 0.72),
			}, 0)
			for k := 1; k <= 14; k++ {
				ry := caseY + caseH*float32(k)/15.0
				p.Line(caseX+spineW*0.18, ry, caseX+spineW*0.84, ry, max(0.6, s*0.0022), white.Alpha(0.22))
			}
			// Hinge crease separating spine and tray.
			p.Line(caseX+spineW, caseY, caseX+spineW, caseY+caseH, max(1, s*0.0035), black.Alpha(0.55))
			p.Line(caseX+spineW+s*0.003, caseY, caseX+spineW+s*0.003, caseY+caseH, max(0.75, s*0.0025), white.Alpha(0.28))

			// Right-side acrylic bevel shadow & diagonal studio reflection across cover.
			p.FillGradient(ui.Rect{X: caseX + caseW - s*0.032, Y: caseY, W: s * 0.032, H: caseH}, ui.LinearGradient{
				Angle: 90,
				From:  black.Alpha(0),
				To:    black.Alpha(0.32),
			}, 0)
			p.FillGradient(caseRect, ui.LinearGradient{
				Angle: 132,
				Stops: []ui.GradientStop{
					{Color: white.Alpha(0.22), At: 0.0},
					{Color: white.Alpha(0.06), At: 0.32},
					{Color: white.Alpha(0), At: 0.48},
					{Color: white.Alpha(0.08), At: 1.0},
				},
			}, 0)
		})
		// Outer crystal polycarbonate rim & specular catch.
		p.Stroke(caseRect, white.Alpha(0.34), caseR, max(1, s*0.004))
		p.Stroke(ui.Rect{X: caseRect.X + 1.5, Y: caseRect.Y + 1.5, W: caseRect.W - 3, H: caseRect.H - 3}, black.Alpha(0.35), max(1, caseR-1.5), max(0.75, s*0.0025))
	})
}

// acousticHalo renders a floating luminous cover orb surrounded by a 64-ray
// symmetrical audio-reactive corona and subtle orbiting light arc.
func (a *app) acousticHalo(c *ui.Context, art *artwork, size float32, tint ui.Color) {
	bmp := bitmap(art)
	playing := a.pl.Playing()
	on := float32(0)
	if playing {
		on = 1
	}
	wrap := ui.Box(c.Key("acoustic-halo")).Fill()
	energyScale := clamp01(a.playerMotion(c, wrap, "halo-energy", on, 650*time.Millisecond))

	wrap.Draw(func(p *ui.Painter, r ui.Rect) {
		s := r.W
		cx, cy := r.X+s*0.5, r.Y+s*0.5
		spin := a.spinning(p, 16)
		orbitSpin := float64(a.spinning(p, 34)) * math.Pi / 180.0
		levels := a.styleLevels(playing)
		bass := avgBands(levels, 0, 5) * energyScale

		glowTint := tint.Mix(white, 0.30)
		iceTip := tint.Mix(white, 0.78)

		// Deep reactive bioluminescent aura behind the cover.
		auraR := s * (0.45 + 0.045*bass)
		p.FillRadialGradient(circle(cx, cy, auraR), ui.RadialGradient{Stops: []ui.GradientStop{
			{Color: glowTint.Alpha(0.42 + 0.24*bass), At: 0.35},
			{Color: tint.Alpha(0.22 + 0.14*bass), At: 0.70},
			{Color: tint.Alpha(0), At: 1.00},
		}}, auraR)

		// Fine architectural orbital guide rings.
		outerRingR := s * 0.458
		innerHaloR := s * 0.335
		p.Stroke(circle(cx, cy, outerRingR), white.Alpha(0.10), outerRingR, max(0.75, s*0.0022))
		p.Stroke(circle(cx, cy, innerHaloR), white.Alpha(0.16), innerHaloR, max(0.75, s*0.0025))

		// Slow orbiting luminous comet trail along outer guide ring.
		if playing {
			const cometSegs = 28
			arcSpan := math.Pi * 0.85
			pts := make([][2]float32, 0, cometSegs+1)
			for i := 0; i <= cometSegs; i++ {
				a := orbitSpin + float64(i)/cometSegs*arcSpan
				pts = append(pts, [2]float32{
					cx + outerRingR*float32(math.Cos(a)),
					cy + outerRingR*float32(math.Sin(a)),
				})
			}
			mid := len(pts) / 2
			p.StrokePolyline(pts[:mid+1], max(1.0, s*0.003), iceTip.Alpha(0.24))
			p.StrokePolyline(pts[mid:], max(1.6, s*0.0052), iceTip.Alpha(0.72))
			head := pts[len(pts)-1]
			headR := max(2.2, s*0.0075)
			p.Fill(circle(head[0], head[1], headR), white.Alpha(0.90), headR)
		}

		// 64 symmetric radial spectrum rays encircling the cover orb.
		const totalRays = 64
		const quarterRays = totalRays / 4
		baseR := s * 0.340
		maxRay := s * 0.104
		strokeW := max(2.0, s*0.0068)

		for i := range totalRays {
			// Four-quadrant mirror with smooth band interpolation so crown waves flow seamlessly.
			q := i % quarterRays
			if (i/quarterRays)%2 == 1 {
				q = quarterRays - 1 - q
			}
			fBand := float32(q) * float32(player.Bands-5) / float32(quarterRays)
			b0 := int(fBand)
			frac := fBand - float32(b0)
			amp := (levels[b0]*(1-frac) + levels[b0+1]*frac) * energyScale

			deg := float32(i) * 360.0 / float32(totalRays)
			rayLen := s*0.012 + amp*maxRay
			col := glowTint.Mix(iceTip, amp).Alpha(0.32 + 0.65*amp)
			p.Transform(ui.Rotation(deg), cx, cy, func() {
				p.Fill(ui.Rect{
					X: cx - strokeW/2,
					Y: cy - (baseR + rayLen),
					W: strokeW,
					H: rayLen,
				}, col, strokeW/2)
				dotR := strokeW * 0.56
				p.Fill(circle(cx, cy-(baseR+rayLen), dotR), iceTip.Alpha(0.40+0.60*amp), dotR)
			})
		}

		// Center floating circular cover orb.
		coverR := s * 0.305
		p.FillRadialGradient(circle(cx, cy+s*0.025, coverR*1.12), ui.RadialGradient{Stops: []ui.GradientStop{
			{Color: black.Alpha(0.70), At: 0.45},
			{Color: black.Alpha(0.25), At: 0.80},
			{Color: black.Alpha(0), At: 1.00},
		}}, coverR*1.12)

		p.Transform(ui.Rotation(spin), cx, cy, func() {
			p.Clip(circle(cx, cy, coverR), coverR, func() {
				if bmp != nil {
					p.Image(bmp, circle(cx, cy, coverR), ui.Cover)
				} else {
					drawCoverFallback(p, circle(cx, cy, coverR), coverR, tint)
				}
			})
		})

		// Glass dome highlight and crisp double rim.
		p.FillGradient(circle(cx, cy, coverR), ui.LinearGradient{
			Angle: 135,
			Stops: []ui.GradientStop{
				{Color: white.Alpha(0.22), At: 0},
				{Color: white.Alpha(0.03), At: 0.40},
				{Color: black.Alpha(0.22), At: 1},
			},
		}, coverR)
		p.Stroke(circle(cx, cy, coverR), white.Alpha(0.38), coverR, max(1.0, s*0.004))
		p.Stroke(circle(cx, cy, coverR*0.975), glowTint.Alpha(0.45), coverR*0.975, max(0.75, s*0.0022))
	})
}

// galleryPolaroid renders an archival cotton-paper Polaroid instant frame with
// the cover mounted in a recessed photo well, crisp gallery ink typography, and
// a live micro-equalizer + timestamp footer.
func (a *app) galleryPolaroid(c *ui.Context, tr *music.Track, art *artwork, size float32, tint ui.Color) {
	bmp := bitmap(art)
	playing := a.pl.Playing()
	on := float32(0)
	if playing {
		on = 1
	}

	cardW, cardH := size*0.84, size*0.96
	pad := cardW * 0.064
	photoSize := cardW - 2*pad
	cardR := size * 0.036

	ui.Column(c).Fill().Center().Children(func() {
		card := ui.Box(c.Key("gallery-polaroid")).Size(cardW, cardH).Radius(cardR).Shadow(0, 26, 56, -10, ui.RGBA(0, 0, 0, 0.62))
		eqScale := clamp01(a.playerMotion(c, card, "polaroid-eq", on, 500*time.Millisecond))

		card.Draw(func(p *ui.Painter, r ui.Rect) {
			s := size
			// Warm museum archival ivory paper with directional studio lighting.
			p.FillGradient(r, ui.LinearGradient{
				Angle: 145,
				From:  ui.Hex("#f5f2eb"),
				To:    ui.Hex("#e7e0d3"),
			}, cardR)
			p.Stroke(r, white.Alpha(0.70), cardR, max(0.9, s*0.003))

			// Recessed square photo window.
			photo := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: photoSize, H: photoSize}
			photoR := s * 0.012
			p.Clip(photo, photoR, func() {
				if bmp != nil {
					p.Image(bmp, photo, ui.Cover)
				} else {
					drawCoverFallback(p, photo, photoR, tint)
				}
				// Glossy photographic emulsion sheen.
				p.FillGradient(photo, ui.LinearGradient{
					Angle: 132,
					Stops: []ui.GradientStop{
						{Color: white.Alpha(0.18), At: 0},
						{Color: white.Alpha(0.02), At: 0.42},
						{Color: black.Alpha(0.10), At: 1},
					},
				}, 0)
				// Ultra-thin hairline progress rail embedded along bottom edge of photo.
				barH := max(2.2, s*0.0075)
				barY := photo.Y + photo.H - barH
				p.Fill(ui.Rect{X: photo.X, Y: barY, W: photo.W, H: barH}, black.Alpha(0.28), 0)
				prog := a.progress()
				if prog > 0 {
					p.Fill(ui.Rect{X: photo.X, Y: barY, W: photo.W * prog, H: barH}, tint.Mix(white, 0.35), 0)
				}
			})
			p.Stroke(photo, ui.RGBA(35, 30, 24, 0.24), photoR, max(0.75, s*0.0025))

			// Right-aligned live micro-equalizer & time readout in the bottom chin.
			chinY := photo.Y + photo.H
			chinH := r.Y + r.H - chinY
			levels := a.styleLevels(playing)

			timeStr := formatClock(a.pl.Position()) + " / " + formatClock(trackDuration(a, tr))
			timeSpan := ui.Span{
				Text:          timeStr,
				Size:          max(9.5, cardW*0.030),
				Weight:        600,
				LetterSpacing: 0.4,
				Color:         ui.Hex("#6a645a"),
			}
			tw, th := p.MeasureText(0, timeSpan)
			rightEdge := r.X + cardW - pad
			timeY := chinY + chinH*0.58
			p.RichText(rightEdge-tw, timeY-th/2, 0, timeSpan)

			// 5 minimalist equalizer bars tucked neatly above the timestamp.
			const eqBars = 5
			barW := max(2.0, cardW*0.011)
			barGap := barW * 1.15
			eqW := float32(eqBars)*barW + float32(eqBars-1)*barGap
			eqX0 := rightEdge - eqW
			eqBaseY := timeY - th*0.85
			maxH := chinH * 0.24
			eqCol := tint.Mix(ui.Hex("#2a2620"), 0.35)
			for i := range eqBars {
				amp := levels[i*3+1] * eqScale
				bh := max(barW, barW+amp*maxH)
				bx := eqX0 + float32(i)*(barW+barGap)
				p.Fill(ui.Rect{X: bx, Y: eqBaseY - bh, W: barW, H: bh}, eqCol.Alpha(0.45+0.55*eqScale), barW/2)
			}
		})
		card.Children(func() {
			chinTop := pad + photoSize + cardH*0.042
			ui.Column(c).Absolute().Top(chinTop).Left(pad).Right(pad + cardW*0.30).Gap(cardW * 0.012).PassThrough().Children(func() {
				ui.Text(c, tr.Name).FontSize(max(13, cardW*0.056)).FontWeight(800).LetterSpacing(-0.2).TextColor(ui.Hex("#1b1a17")).SingleLine().PassThrough()
				ui.Text(c, artistNames(tr.Artists)).FontSize(max(11, cardW*0.038)).FontWeight(500).TextColor(ui.Hex("#676157")).SingleLine().PassThrough()
			})
		})
	})
}

// hifiDeck renders a brushed midnight-titanium Class-A Hi-Fi receiver chassis
// with top artwork + OLED readout bay and dual warm-amber backlit analog VU meters.
func (a *app) hifiDeck(c *ui.Context, tr *music.Track, art *artwork, size float32, tint ui.Color) {
	bmp := bitmap(art)
	playing := a.pl.Playing()
	on := float32(0)
	if playing {
		on = 1
	}

	deckW, deckH := size*0.96, size*0.88
	deckR := size * 0.044
	inset := size * 0.038
	innerX := inset
	innerY := inset
	innerW := deckW - 2*inset
	innerH := deckH - 2*inset
	topH := innerH * 0.42
	vuGapY := innerH * 0.055
	vuY := innerY + topH + vuGapY
	vuH := innerH - topH - vuGapY
	artSize := topH - size*0.016
	panelX := innerX + artSize + size*0.032

	ui.Column(c).Fill().Center().Children(func() {
		deck := ui.Box(c.Key("hifi-deck")).Size(deckW, deckH).Radius(deckR).Shadow(0, 28, 60, -10, ui.RGBA(0, 0, 0, 0.72))
		lamp := clamp01(a.playerMotion(c, deck, "vu-lamp", on, 600*time.Millisecond))

		deck.Draw(func(p *ui.Painter, r ui.Rect) {
			s := size
			// Brushed dark titanium chassis.
			p.FillGradient(r, ui.LinearGradient{
				Angle: 168,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#30343e"), At: 0.00},
					{Color: ui.Hex("#1b1e25"), At: 0.45},
					{Color: ui.Hex("#101217"), At: 1.00},
				},
			}, deckR)
			p.Stroke(r, white.Alpha(0.24), deckR, max(1.0, s*0.0038))
			p.Stroke(ui.Rect{X: r.X + 2, Y: r.Y + 2, W: r.W - 4, H: r.H - 4}, black.Alpha(0.55), max(1, deckR-2), max(0.8, s*0.003))

			// Recessed faceplate frame.
			face := ui.Rect{X: r.X + inset*0.6, Y: r.Y + inset*0.6, W: r.W - inset*1.2, H: r.H - inset*1.2}
			p.Fill(face, ui.Hex("#111319"), deckR*0.65)
			p.Stroke(face, white.Alpha(0.08), deckR*0.65, max(0.75, s*0.0025))

			// 4 corner machined chassis screws.
			screwOffset := inset * 0.34
			screwR := max(2.4, s*0.009)
			for _, pt := range [][2]float32{
				{r.X + screwOffset, r.Y + screwOffset},
				{r.X + r.W - screwOffset, r.Y + screwOffset},
				{r.X + screwOffset, r.Y + r.H - screwOffset},
				{r.X + r.W - screwOffset, r.Y + r.H - screwOffset},
			} {
				p.Fill(circle(pt[0], pt[1], screwR), ui.Hex("#282c34"), screwR)
				p.Stroke(circle(pt[0], pt[1], screwR), black.Alpha(0.75), screwR, max(0.7, s*0.0022))
				p.Line(pt[0]-screwR*0.5, pt[1]-screwR*0.5, pt[0]+screwR*0.5, pt[1]+screwR*0.5, max(0.8, s*0.0025), black.Alpha(0.65))
			}

			// Top-left recessed cover art display window.
			artRect := ui.Rect{X: r.X + innerX, Y: r.Y + innerY + size*0.008, W: artSize, H: artSize}
			artR := s * 0.020
			p.Clip(artRect, artR, func() {
				if bmp != nil {
					p.Image(bmp, artRect, ui.Cover)
				} else {
					drawCoverFallback(p, artRect, artR, tint)
				}
				p.FillGradient(artRect, ui.LinearGradient{
					Angle: 135,
					From:  white.Alpha(0.16),
					To:    black.Alpha(0.14),
				}, 0)
			})
			p.Stroke(artRect, white.Alpha(0.16), artR, max(0.9, s*0.003))

			// Top-right recessed OLED status & progress panel.
			panelRect := ui.Rect{
				X: r.X + panelX,
				Y: artRect.Y,
				W: innerX + innerW - panelX,
				H: artRect.H,
			}
			p.Fill(panelRect, ui.Hex("#090b0f"), artR)
			p.Stroke(panelRect, white.Alpha(0.09), artR, max(0.75, s*0.0025))

			// Glowing amber Class-A vacuum indicator + label.
			ledX := panelRect.X + s*0.032
			ledY := panelRect.Y + s*0.036
			ledR := max(2.2, s*0.0085)
			amber := ui.Hex("#ffaa44")
			if lamp > 0.02 {
				p.FillRadialGradient(circle(ledX, ledY, ledR*3.4), ui.RadialGradient{Stops: []ui.GradientStop{
					{Color: amber.Alpha(0.75 * lamp), At: 0},
					{Color: amber.Alpha(0), At: 1},
				}}, ledR*3.4)
			}
			p.Fill(circle(ledX, ledY, ledR), ui.Hex("#473018").Mix(ui.Hex("#ffd085"), lamp), ledR)

			badgeSpan := ui.Span{
				Text:          "CLASS-A · HI-RES AUDIO",
				Size:          max(8.5, s*0.023),
				Weight:        700,
				LetterSpacing: 1.1,
				Color:         ui.Hex("#d8b67b").Alpha(0.55 + 0.45*lamp),
			}
			_, bth := p.MeasureText(0, badgeSpan)
			p.RichText(ledX+ledR*2.2, ledY-bth/2, 0, badgeSpan)

			// Progress bar & clock in bottom section of OLED panel.
			railX := panelRect.X + s*0.028
			railW := panelRect.W - s*0.056
			railY := panelRect.Y + panelRect.H - s*0.032
			railH := max(2.5, s*0.008)
			p.Fill(ui.Rect{X: railX, Y: railY, W: railW, H: railH}, white.Alpha(0.10), railH/2)
			prog := a.progress()
			if prog > 0 {
				p.Fill(ui.Rect{X: railX, Y: railY, W: railW * prog, H: railH}, amber.Alpha(0.60+0.40*lamp), railH/2)
			}

			clkText := formatClock(a.pl.Position()) + "  /  " + formatClock(trackDuration(a, tr))
			clkSpan := ui.Span{
				Text:          clkText,
				Size:          max(9, s*0.025),
				Weight:        600,
				LetterSpacing: 0.4,
				Color:         ui.Hex("#c8a972").Alpha(0.75 + 0.25*lamp),
			}
			_, cth := p.MeasureText(0, clkSpan)
			p.RichText(railX, railY-cth-s*0.012, 0, clkSpan)

			// Dual warm-amber backlit analog VU meters in the lower bay.
			levels := a.styleLevels(playing)
			leftVal := avgBands(levels, 0, 10)
			rightVal := avgBands(levels, 8, 20)
			if playing {
				t := a.pl.Position().Seconds()
				leftVal = clamp01(leftVal*0.82 + 0.18*float32(0.5+0.5*math.Sin(t*7.2+0.4)))
				rightVal = clamp01(rightVal*0.76 + 0.24*float32(0.5+0.5*math.Cos(t*6.5+1.7)))
			}

			vuGapX := innerW * 0.036
			meterW := (innerW - vuGapX) / 2
			meterR := s * 0.024
			channels := []struct {
				label string
				val   float32
				x     float32
			}{
				{"L", leftVal * lamp, r.X + innerX},
				{"R", rightVal * lamp, r.X + innerX + meterW + vuGapX},
			}

			for _, ch := range channels {
				mRect := ui.Rect{X: ch.x, Y: r.Y + vuY, W: meterW, H: vuH}
				p.Clip(mRect, meterR, func() {
					// Rich vintage tungsten backlit dial face (Radius: 0 spans to farthest corner).
					p.FillRadialGradient(mRect, ui.RadialGradient{
						Center: ui.Point{X: 0.5, Y: 0.58},
						Stops: []ui.GradientStop{
							{Color: ui.Hex("#2c241b").Mix(ui.Hex("#fff2cc"), lamp), At: 0.00},
							{Color: ui.Hex("#231c15").Mix(ui.Hex("#ffcb6b"), lamp), At: 0.55},
							{Color: ui.Hex("#18130f").Mix(ui.Hex("#c9731b"), lamp), At: 0.85},
							{Color: ui.Hex("#120f0c").Mix(ui.Hex("#6d340a"), lamp), At: 1.00},
						},
					}, 0)

					pivX := mRect.X + mRect.W*0.5
					pivY := mRect.Y + mRect.H*1.04
					arcR := mRect.H * 0.78

					// Continuous calibrated VU scale arc (-44 deg to +44 deg).
					const tickCount = 24
					arcLineR := arcR * 0.86
					var stdPts, peakPts [][2]float32
					for t := 0; t <= tickCount; t++ {
						frac := float32(t) / tickCount
						angRad := float64(lerp(-44, 44, frac)-90) * math.Pi / 180.0
						pt := [2]float32{pivX + arcLineR*float32(math.Cos(angRad)), pivY + arcLineR*float32(math.Sin(angRad))}
						if frac <= 0.68 {
							stdPts = append(stdPts, pt)
						}
						if frac >= 0.66 {
							peakPts = append(peakPts, pt)
						}
					}
					arcCol := ui.Hex("#c8a878").Alpha(0.45).Mix(ui.Hex("#2b1706").Alpha(0.78), lamp)
					p.StrokePolyline(stdPts, max(1.2, s*0.0040), arcCol)
					p.StrokePolyline(peakPts, max(1.6, s*0.0052), ui.Hex("#cc2424").Alpha(0.90))

					// Radial dB ticks rotated cleanly from the pivot.
					for t := 0; t <= tickCount; t++ {
						frac := float32(t) / tickCount
						angDeg := lerp(-44, 44, frac)
						isMajor := t%4 == 0
						isPeak := frac >= 0.68
						inR := arcR * 0.86
						if isMajor {
							inR = arcR * 0.77
						}
						outR := arcR * 0.94
						col := ui.Hex("#c8a878").Alpha(0.55).Mix(ui.Hex("#2b1706").Alpha(0.84), lamp)
						if isPeak {
							col = ui.Hex("#c82222").Alpha(0.92)
						}
						wTick := max(0.9, s*0.0028)
						if isMajor {
							wTick = max(1.4, s*0.0044)
						}
						p.Transform(ui.Rotation(angDeg), pivX, pivY, func() {
							p.Fill(ui.Rect{X: pivX - wTick/2, Y: pivY - outR, W: wTick, H: outR - inR}, col, wTick/2)
						})
					}

					// Scale numerals & channel/VU emblems.
					drawLabel := func(txt string, lx, ly, sz float32, col ui.Color) {
						sp := ui.Span{Text: txt, Size: sz, Weight: 800, LetterSpacing: 0.5, Color: col}
						lw, lh := p.MeasureText(0, sp)
						p.RichText(lx-lw/2, ly-lh/2, 0, sp)
					}
					ink := ui.Hex("#cbb086").Alpha(0.65).Mix(ui.Hex("#241205").Alpha(0.86), lamp)
					drawLabel("VU", pivX, mRect.Y+mRect.H*0.58, max(10, mRect.W*0.095), ink)
					drawLabel(ch.label, mRect.X+mRect.W*0.14, mRect.Y+mRect.H*0.18, max(9, mRect.W*0.075), ink)
					drawLabel("+3dB", mRect.X+mRect.W*0.84, mRect.Y+mRect.H*0.18, max(8, mRect.W*0.058), ui.Hex("#c62424").Alpha(0.92))

					// Physical pivoting VU needle + subtle drop shadow.
					needleDeg := lerp(-36, 36, clamp01(ch.val))
					tipR := arcR * 0.95
					baseNR := arcR * 0.22
					nw := max(2.0, s*0.0062)
					needleBody := ui.Hex("#dfd0b4").Mix(ui.Hex("#1c0e04"), lamp)
					tipStartR := lerp(baseNR, tipR, 0.78)

					p.Transform(ui.Rotation(needleDeg), pivX+2, pivY+3, func() {
						p.Fill(ui.Rect{X: pivX + 2 - nw/2, Y: pivY + 3 - tipR, W: nw, H: tipR - baseNR}, black.Alpha(0.28), nw/2)
					})
					p.Transform(ui.Rotation(needleDeg), pivX, pivY, func() {
						p.Fill(ui.Rect{X: pivX - nw/2, Y: pivY - tipR, W: nw, H: tipR - baseNR}, needleBody, nw/2)
						tipW := nw * 1.12
						p.Fill(ui.Rect{X: pivX - tipW/2, Y: pivY - tipR, W: tipW, H: tipR - tipStartR}, ui.Hex("#e03128"), tipW/2)
					})

					// Bottom metallic pivot dome.
					capR := mRect.W * 0.088
					p.Fill(circle(pivX, mRect.Y+mRect.H, capR), ui.Hex("#1e2026"), capR)
					p.Stroke(circle(pivX, mRect.Y+mRect.H, capR), white.Alpha(0.22), capR, max(0.8, s*0.0025))

					// Glass reflection over the recessed meter bezel.
					p.FillGradient(mRect, ui.LinearGradient{
						Angle: 128,
						Stops: []ui.GradientStop{
							{Color: white.Alpha(0.22), At: 0.0},
							{Color: white.Alpha(0.03), At: 0.34},
							{Color: black.Alpha(0.14), At: 1.0},
						},
					}, 0)
				})
				p.Stroke(mRect, black.Alpha(0.75), meterR, max(1.2, s*0.0045))
				p.Stroke(ui.Rect{X: mRect.X + 1, Y: mRect.Y + 1, W: mRect.W - 2, H: mRect.H - 2}, white.Alpha(0.16), max(1, meterR-1), max(0.75, s*0.0022))
			}
		})

		// OLED panel track title & artist text children (PassThrough so drag/fling still works).
		deck.Children(func() {
			textLeft := panelX + size*0.028
			textRight := inset + size*0.028
			ui.Column(c).Absolute().Top(inset + size*0.070).Left(textLeft).Right(textRight).Gap(size * 0.008).PassThrough().Children(func() {
				ui.Text(c, tr.Name).FontSize(max(13, size*0.044)).FontWeight(800).LetterSpacing(-0.2).TextColor(ui.Hex("#f3f4f6")).SingleLine().PassThrough()
				ui.Text(c, artistNames(tr.Artists)).FontSize(max(11, size*0.032)).FontWeight(500).TextColor(ui.Hex("#9ca3af")).SingleLine().PassThrough()
			})
		})
	})
}
