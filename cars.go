package main

import (
	"database/sql"
	"encoding/json"
	"time"
)

// Cars: what Laertes learned about each car it saw, kept between visits. The page owns the
// layout of a car's state (units found, their identification and faults); it is stored per car
// key — the VIN, or "project:<name>" when ODIS knows no VIN (a bench). Every "Scan all unit
// DTCs" is kept too, so a scan can be compared with any earlier one of the same car.

func migrateCars(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS cars (
	key     TEXT PRIMARY KEY,
	project TEXT NOT NULL DEFAULT '',
	updated TEXT NOT NULL,
	state   TEXT NOT NULL DEFAULT '{}'
);
CREATE TABLE IF NOT EXISTS dtc_scans (
	id      INTEGER PRIMARY KEY AUTOINCREMENT,
	car     TEXT NOT NULL,
	at      TEXT NOT NULL,
	summary TEXT NOT NULL DEFAULT '',
	faults  INTEGER NOT NULL DEFAULT 0,
	data    TEXT NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS dtc_scans_car ON dtc_scans (car, at);`)
	return err
}

// Car is one car Laertes saw, as listed (without its state).
type Car struct {
	Key     string `json:"key"`
	Project string `json:"project"`
	Updated string `json:"updated"`
	Scans   int    `json:"scans"`
}

// Cars lists the cars, the most recently seen first.
func (s *Store) Cars() ([]Car, error) {
	rows, err := s.db.Query(`SELECT c.key, c.project, c.updated, (SELECT count(*) FROM dtc_scans d WHERE d.car=c.key)
		FROM cars c ORDER BY c.updated DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Car{}
	for rows.Next() {
		var c Car
		if err := rows.Scan(&c.Key, &c.Project, &c.Updated, &c.Scans); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CarState returns the stored state of a car, {} for a car not seen before.
func (s *Store) CarState(key string) (json.RawMessage, error) {
	var v string
	err := s.db.QueryRow(`SELECT state FROM cars WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return json.RawMessage("{}"), nil
	}
	if err != nil {
		return nil, err
	}
	return json.RawMessage(v), nil
}

// SetCarState replaces the state of a car.
func (s *Store) SetCarState(key, project string, state json.RawMessage) error {
	_, err := s.db.Exec(`INSERT INTO cars (key, project, updated, state) VALUES (?, ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET project=excluded.project, updated=excluded.updated, state=excluded.state`,
		key, project, time.Now().Format(time.RFC3339), string(state))
	return err
}

// DeleteCar forgets a car and its DTC scans.
func (s *Store) DeleteCar(key string) error {
	if _, err := s.db.Exec(`DELETE FROM dtc_scans WHERE car=?`, key); err != nil {
		return err
	}
	_, err := s.db.Exec(`DELETE FROM cars WHERE key=?`, key)
	return err
}

// DtcScan is one "Scan all unit DTCs" of a car; Data (the page's layout) only when asked for one.
type DtcScan struct {
	ID      int64           `json:"id"`
	Car     string          `json:"car"`
	At      string          `json:"at"`
	Summary string          `json:"summary"`
	Faults  int             `json:"faults"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// AddDtcScan stores a scan and returns its id; at defaults to now.
func (s *Store) AddDtcScan(d *DtcScan) error {
	if d.At == "" {
		d.At = time.Now().Format(time.RFC3339)
	}
	if len(d.Data) == 0 {
		d.Data = json.RawMessage("{}")
	}
	r, err := s.db.Exec(`INSERT INTO dtc_scans (car, at, summary, faults, data) VALUES (?, ?, ?, ?, ?)`,
		d.Car, d.At, d.Summary, d.Faults, string(d.Data))
	if err != nil {
		return err
	}
	d.ID, err = r.LastInsertId()
	return err
}

// DtcScans lists the scans of a car, newest first, without their data.
func (s *Store) DtcScans(car string) ([]DtcScan, error) {
	rows, err := s.db.Query(`SELECT id, car, at, summary, faults FROM dtc_scans WHERE car=? ORDER BY at DESC, id DESC`, car)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DtcScan{}
	for rows.Next() {
		var d DtcScan
		if err := rows.Scan(&d.ID, &d.Car, &d.At, &d.Summary, &d.Faults); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// DtcScanByID returns one scan with its data, nil when there is none.
func (s *Store) DtcScanByID(id int64) (*DtcScan, error) {
	var d DtcScan
	var data string
	err := s.db.QueryRow(`SELECT id, car, at, summary, faults, data FROM dtc_scans WHERE id=?`, id).
		Scan(&d.ID, &d.Car, &d.At, &d.Summary, &d.Faults, &data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	d.Data = json.RawMessage(data)
	return &d, nil
}

// DeleteDtcScan removes one scan.
func (s *Store) DeleteDtcScan(id int64) error {
	_, err := s.db.Exec(`DELETE FROM dtc_scans WHERE id=?`, id)
	return err
}
