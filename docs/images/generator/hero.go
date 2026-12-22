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
	heroRadius = 2.0
	heroReach  = 480.0
)

func hero(t theme) []*panel {
	mass, crowd := geom.Pt(322.0, 146.0), geom.Pt(726.0, 94.0)
	view := geom.Bx(geom.Pt(676.0, 38.0), geom.Pt(840.0, 170.0))
	bodies := swarm(mass, crowd)
	index := spatial.NewHash[int](heroCell)
	for key, body := range bodies {
		index.Set(key, body.Bounds())
	}

	p := newPanel(t, "index.QueryBox(view)", 1, heroCell)
	p.clip(heroArea())
	for _, cell := range p.cells(heroArea()) {
		fill, opacity := t.accent, 0.03+float64(0.012*float64(len(index.QueryBox(cell))))
		if view.IntersectsBox(cell) {
			fill, opacity = t.cool, 0.18
		}
		p.outline(cell.Shrink(1.5), style{fill: fill, opacity: opacity})
	}

	returned := map[int]bool{}
	for _, key := range index.QueryBox(view) {
		returned[key] = true
	}
	for key, body := range bodies {
		if returned[key] {
			p.circle(body.Center, 3.6, style{fill: t.cool})
			continue
		}
		strength := fade(body.Center.DistanceTo(mass), heroReach)
		p.circle(body.Center, hundredths(1.6+float64(1.6*strength)), style{fill: t.accent, opacity: 0.3 + float64(0.7*strength)})
	}
	p.outline(view, style{stroke: t.cool, width: 3})
	p.circle(mass, 18, style{fill: t.page})
	p.polygon(geom.RegularPolygonWithOrientation(mass, geom.SzU(14.0), 6, geom.OrientationPointyTop).Polygon().Points, style{fill: t.ink})
	p.note = fmt.Sprintf("%d keys of %d", len(returned), len(bodies))

	return []*panel{p}
}

func swarm(mass, crowd point) []geom.Circle[float64] {
	random := rand.New(rand.NewPCG(4, 1))
	near := func(at, center point, spread float64) float64 {
		reach := at.DistanceTo(center) / spread

		return 1 / (1 + float64(reach*reach*reach))
	}

	var bodies []geom.Circle[float64]
	for len(bodies) < heroCrowd {
		body := geom.Circ(geom.Pt(random.Float64()*heroWidth, random.Float64()*heroDepth), heroRadius)
		chance := max(near(body.Center, mass, 130), 0.6*near(body.Center, crowd, 65), 0.05)
		if random.Float64() < chance && !crowded(bodies, body) {
			bodies = append(bodies, body)
		}
	}

	return bodies
}

func crowded(bodies []geom.Circle[float64], body geom.Circle[float64]) bool {
	for _, other := range bodies {
		if other.DistanceToCircle(body) < heroRadius*2 {
			return true
		}
	}

	return false
}
