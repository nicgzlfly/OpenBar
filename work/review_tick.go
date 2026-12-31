package main

func (a *application) drawingStep(d *drawing) float64 {
	if d.Pane != (paneRef{}) || d.Kind == "brush" {
		return 0
	}
	return a.tick(a.symbol)
}
func (a *application) alignPoint(p point, pane int64) point {
	if pane == 0 {
		p.P = reviewRound(p.P, a.tick(a.symbol))
	}
	return p
}

// A single tick delta keeps a channel parallel. Legacy off-grid anchors
// are normalized only when their drawing is moved or copied.
func (a *application) alignTranslation(d *drawing, orig []point) {
	tick := a.drawingStep(d)
	if tick <= 0 || len(orig) == 0 || len(orig) != len(d.Pts) {
		return
	}
	delta := reviewRound(d.Pts[0].P-orig[0].P, tick)
	for i, p := range orig {
		d.Pts[i].P = reviewRound(p.P+delta, tick)
	}
}
