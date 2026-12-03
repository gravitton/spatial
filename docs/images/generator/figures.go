package main

import (
	"fmt"
	"math"
	"slices"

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

	inBox := yardPanel(t, "QueryBox(camera)", camera.IntersectsBox)
	boxKeys := index.QueryBox(camera)
	inBox.stored(boxKeys)
	inBox.outline(camera, style{stroke: t.cool, width: 2.5, dashed: true})
	inBox.note = fmt.Sprintf("%d keys", len(boxKeys))

	atPoint := yardPanel(t, "QueryPoint(cursor)", func(box geom.Box[float64]) bool {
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
	segment := yardPanel(t, "QuerySegment(sight)", sight.IntersectsBox)
	segment.numbered(slices.Collect(index.QuerySegment(sight)))
	segment.segment(sight, t.cool, false)
	segment.dot(guard, t.cool)
	segment.dot(target, t.cool)
	segment.label(guard.AddXY(10, -8), "guard", t.cool)
	segment.label(target.AddXY(-12, -8), "target", t.cool)
	segment.note = "a line of sight, read until the first wall"

	turret, aim := geom.Pt(186.0, 90.0), geom.Vec(-3.0, -1.0)
	shot := geom.Ry(turret, aim)
	inside, _ := shot.ClipBox(yard)
	ray := yardPanel(t, "QueryRay(shot)", shot.IntersectsBox)
	ray.numbered(slices.Collect(index.QueryRay(shot)))
	ray.segment(inside, t.cool, false)
	ray.arrow(ray.pixel(inside.End), ray.pixel(inside.End.Add(aim.Normalize().Multiply(18))), style{stroke: t.cool, width: 2, dashed: true})
	ray.dot(turret, t.cool)
	ray.label(turret.AddXY(-12, 8), "turret", t.cool)
	ray.note = "a shot with no end, walked from the turret"

	return []*panel{segment, ray}
}

func overlapOf(a, b geom.Box[float64]) geom.Box[float64] {
	return geom.Bx(
		geom.Pt(math.Max(a.Min.X, b.Min.X), math.Max(a.Min.Y, b.Min.Y)),
		geom.Pt(math.Min(a.Max.X, b.Max.X), math.Min(a.Max.Y, b.Max.Y)),
	)
}
