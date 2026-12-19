package main

import (
	"encoding/json"
	"os"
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

// The VCI DLL's counters file is read into VCIStats; a missing or garbled file gives Age -1.
func TestReadVCIStats(t *testing.T) {
	old := vciStatsPath
	defer func() { vciStatsPath = old }()
	vciStatsPath = filepath.Join(t.TempDir(), "vci-stats.txt")
	if s := readVCIStats(); s.Age != -1 {
		t.Fatalf("missing file: %+v", s)
	}
	os.WriteFile(vciStatsPath, []byte("123456 1048576 2048 4096 512\r\n"), 0o644)
	s := readVCIStats()
	if s.Tick != 123456 || s.TxBytes != 1048576 || s.RxBytes != 2048 || s.TxMsgs != 4096 || s.RxMsgs != 512 || s.Age < 0 {
		t.Fatalf("stats: %+v", s)
	}
	os.WriteFile(vciStatsPath, []byte("garbage"), 0o644)
	if s := readVCIStats(); s.Age != -1 {
		t.Fatalf("garbled file: %+v", s)
	}
}
