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
