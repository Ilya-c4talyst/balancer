package backends

type BackendInfo struct {
	id          int
	URL         string
	Active      bool
	FailedCount int
}

func (b *BackendInfo) CheckActive() {
	if b.FailedCount >= 3 {
		b.Active = false
	}
}

func (b *BackendInfo) RecoverActive() {
	b.FailedCount = 0
	b.Active = true
}
