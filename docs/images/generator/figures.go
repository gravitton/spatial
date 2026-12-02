package main

import (
	"fmt"
	"math"

	geom "github.com/gravitton/geometry"
)

var figures = []figure{
	{"hero", hero},
	{"queries", queries},
	{"casts", casts},
}

func queries(t theme) []*panel {
	index := indexOf(entities, cellSize)
	camera := geom.BoxFromMin(geom.Pt(44.0, 18.0), geom.Sz(68.0, 50.0))
	cursor := geom.Pt(92.0, 60.0)

	inBox := yardPanel(t, "QueryBox(camera)", 2.25, camera.IntersectsBox)
	boxKeys := index.QueryBox(camera)
	inBox.stored(boxKeys)
	inBox.outline(camera, style{stroke: t.cool, width: 2.5, dashed: true})
	inBox.note = fmt.Sprintf("%d keys", len(boxKeys))

	atPoint := yardPanel(t, "QueryPoint(cursor)", 2.25, func(box geom.Box[float64]) bool {
		return box.Contains(cursor)
	})
	pointKeys := index.QueryPoint(cursor)
	atPoint.stored(pointKeys)
	atPoint.dot(cursor, t.cool)
	atPoint.note = fmt.Sprintf("%d key", len(pointKeys))

	return []*panel{inBox, atPoint}
}

func casts(t theme) []*panel {
	index := indexOf(entities, cellSize)
	guard, target := geom.Pt(4.0, 90.0), geom.Pt(188.0, 40.0)
	sight := geom.Seg(guard, target)

	p := yardPanel(t, "QuerySegment(sight)", 4, sight.IntersectsBox)
	var order []int
	for key := range index.QuerySegment(sight) {
		order = append(order, key)
	}
	p.stored(order)
	p.segment(sight, t.cool, false)
	p.dot(guard, t.cool)
	p.dot(target, t.cool)
	p.label(guard.AddXY(10, -8), "guard", t.cool)
	p.label(target.AddXY(-12, -8), "target", t.cool)
	for n, key := range order {
		p.badge(entities[key].Center(), fmt.Sprint(n+1))
	}
	p.note = "keys in the order QuerySegment yields them; a loop that breaks reads only the first"

	return []*panel{p}
}

func overlapOf(a, b geom.Box[float64]) geom.Box[float64] {
	return geom.Bx(
		geom.Pt(math.Max(a.Min.X, b.Min.X), math.Max(a.Min.Y, b.Min.Y)),
		geom.Pt(math.Min(a.Max.X, b.Max.X), math.Min(a.Max.Y, b.Max.Y)),
	)
}
