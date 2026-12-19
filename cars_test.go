package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

// A car's state is replaced on every save, and its DTC scans are listed newest first and
// removed with the car.
func TestCars(t *testing.T) {
	s, err := openStore(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	if v, _ := s.CarState("WVWZZZAUZEP084018"); string(v) != "{}" {
		t.Fatalf("unknown car: %s", v)
	}
	if err := s.SetCarState("WVWZZZAUZEP084018", "VW37X", json.RawMessage(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCarState("WVWZZZAUZEP084018", "VW37X", json.RawMessage(`{"a":2}`)); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.CarState("WVWZZZAUZEP084018"); string(v) != `{"a":2}` {
		t.Fatalf("state: %s", v)
	}
	a := &DtcScan{Car: "WVWZZZAUZEP084018", At: "2026-12-01T10:00:00Z", Summary: "2 faults", Faults: 2, Data: json.RawMessage(`{"units":[]}`)}
	b := &DtcScan{Car: "WVWZZZAUZEP084018", At: "2026-12-08T10:00:00Z", Summary: "1 fault", Faults: 1}
	if err := s.AddDtcScan(a); err != nil {
		t.Fatal(err)
	}
	if err := s.AddDtcScan(b); err != nil {
		t.Fatal(err)
	}
	l, _ := s.DtcScans("WVWZZZAUZEP084018")
	if len(l) != 2 || l[0].ID != b.ID || l[0].Data != nil {
		t.Fatalf("scans: %+v", l)
	}
	d, _ := s.DtcScanByID(a.ID)
	if d == nil || string(d.Data) != `{"units":[]}` {
		t.Fatalf("scan: %+v", d)
	}
	cars, _ := s.Cars()
	if len(cars) != 1 || cars[0].Scans != 2 || cars[0].Project != "VW37X" {
		t.Fatalf("cars: %+v", cars)
	}
	s.DeleteCar("WVWZZZAUZEP084018")
	if l, _ := s.DtcScans("WVWZZZAUZEP084018"); len(l) != 0 {
		t.Fatalf("scans left: %+v", l)
	}
}
