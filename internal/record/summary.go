package record

func (r *Recorder) Summary() map[string]interface{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	return map[string]interface{}{
		"path":         r.path,
		"written":      r.written,
		"open_handles": r.TrackedHandles(),
		"checksum":     r.checksum,
		"limit":        r.limit,
	}
}
