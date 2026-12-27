package field

import "time"

func (r *RenderEditable) canPredict() bool {
	return r.field.Predict != nil && !r.field.Obscure && r.Attached() && r.focused && r.editable() &&
		r.Composition == nil && r.Caret == len(r.Content) && r.Anchor == r.Caret
}

func (r *RenderEditable) cancelPrediction() {
	if r.prediction != nil {
		r.prediction.Stop()
		r.prediction = nil
	}
	if r.suggestion != "" {
		r.suggestion = ""
		r.MarkNeedsPaint()
	}
}

func (r *RenderEditable) schedulePrediction() {
	r.cancelPrediction()
	if !r.canPredict() {
		return
	}
	first := true
	r.prediction = r.NewTicker(func(now time.Duration) {
		if first {
			first = false
			r.prediction.SleepUntil(now + 150*time.Millisecond)
			return
		}
		r.cancelPrediction()
		if r.canPredict() {
			r.suggestion = r.field.Predict(r.Content)
			r.MarkNeedsPaint()
		}
	})
	r.prediction.Start()
}
