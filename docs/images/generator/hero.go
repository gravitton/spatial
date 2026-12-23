package main

import (
	"fmt"
	"math/rand/v2"

	geom "github.com/gravitton/geometry"
	"github.com/gravitton/spatial"
)

const (
	heroCell   = 58.5
	heroCrowd  = 620
	heroRadius = 3.2
	heroReach  = 480.0
)

func hero(t theme) []*panel {
	mass := geom.Pt(322.0, 146.0)
	sight := geom.Seg(geom.Pt(42.0, 262.0), geom.Pt(872.0, 44.0))
	bodies := swarm(mass)
	index := spatial.NewHash[int](heroCell)
	for key, body := range bodies {
		index.Set(key, body.Bounds())
	}

	p := newPanel(t, "index.QuerySegment(sight)", 1, heroCell)
	p.clip(heroArea())
	for _, cell := range p.cells(heroArea()) {
		fill, opacity := t.accent, 0.03+float64(0.012*float64(len(index.QueryBox(cell))))
		if sight.IntersectsBox(cell) {
			fill, opacity = t.cool, 0.18
		}
		p.outline(cell.Shrink(1.5), style{fill: fill, opacity: opacity})
	}

	returned := map[int]bool{}
	for key := range index.QuerySegment(sight) {
		returned[key] = true
	}
	for key, body := range bodies {
		if returned[key] {
			continue
		}
		strength := fade(body.Center.DistanceTo(mass), heroReach)
		p.circle(body.Center, hundredths(1.6+float64(1.6*strength)), style{fill: t.accent, opacity: 0.3 + float64(0.7*strength)})
	}
	p.canvas.line(sight.Start, sight.End, style{stroke: t.page, width: 7})
	p.canvas.line(sight.Start, sight.End, style{stroke: t.cool, width: 2.5})
	for key := range index.QuerySegment(sight) {
		p.circle(bodies[key].Center, 5, style{fill: t.cool, stroke: t.page, width: 1.5})
	}
	p.circle(sight.Start, 5, style{fill: t.page, stroke: t.cool, width: 2.5})
	p.circle(sight.End, 5, style{fill: t.page, stroke: t.cool, width: 2.5})
	p.circle(mass, 18, style{fill: t.page})
	p.polygon(geom.RegularPolygonWithOrientation(mass, geom.SzU(14.0), 6, geom.OrientationPointyTop).Polygon().Points, style{fill: t.ink})
	p.note = fmt.Sprintf("%d keys of %d", len(returned), len(bodies))

	return []*panel{p}
}

func swarm(mass point) []geom.Circle[float64] {
	random := rand.New(rand.NewPCG(4, 1))
	near := func(at, center point, spread float64) float64 {
		reach := at.DistanceTo(center) / spread

		return 1 / (1 + float64(reach*reach*reach))
	}

	var bodies []geom.Circle[float64]
	for len(bodies) < heroCrowd {
		body := geom.Circ(geom.Pt(random.Float64()*heroWidth, random.Float64()*heroDepth), heroRadius)
		chance := max(near(body.Center, mass, 150), 0.05)
		if random.Float64() < chance && !crowded(bodies, body) {
			bodies = append(bodies, body)
		}
	}

	return bodies
}

func crowded(bodies []geom.Circle[float64], body geom.Circle[float64]) bool {
	for _, other := range bodies {
		if other.DistanceToCircle(body) < heroRadius {
			return true
		}
	}

	return false
}
