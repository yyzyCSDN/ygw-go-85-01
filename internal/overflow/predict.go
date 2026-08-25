package overflow

func (d *Detector) Predict(stationID string, current float64) (float64, bool) {
	d.mu.Lock()
	rate := d.rate
	threshold := d.threshold
	d.mu.Unlock()
	if rate <= 0 {
		return current, current >= threshold
	}
	next := current + rate
	return next, next >= threshold
}

