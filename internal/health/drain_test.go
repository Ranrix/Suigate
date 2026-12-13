package health

import "testing"

func TestDrainer(t *testing.T) {
	var d Drainer
	if d.Draining() {
		t.Error("zero value should not be draining")
	}
	d.Start()
	if !d.Draining() {
		t.Error("should be draining after Start")
	}
}

func TestNilDrainerIsNeverDraining(t *testing.T) {
	var d *Drainer
	if d.Draining() {
		t.Error("nil Drainer should always report false so callers need not nil-check")
	}
}
