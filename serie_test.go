package main

import (
	"strings"
	"testing"
	"time"
)

func TestSerie(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	z := func(s string) time.Time {
		w, err := time.ParseInLocation("2006-01-02 15:04", s, berlin)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	for _, f := range []struct{ beginn, regel, ab, soll string }{
		{"2026-03-27 09:00", "FREQ=DAILY", "2026-03-28 00:00", "03-28 09:00,03-29 09:00,03-30 09:00"}, // Zeitumstellung
		{"2020-01-01 09:00", "FREQ=DAILY;INTERVAL=2", "2020-01-02 00:00", "01-03 09:00,01-05 09:00,01-07 09:00"},
		{"2026-12-01 18:00", "FREQ=WEEKLY;BYDAY=TU,TH;WKST=MO", "2026-12-02 00:00", "12-03 18:00,12-08 18:00,12-10 18:00"},
		{"2026-12-01 18:00", "FREQ=WEEKLY;INTERVAL=2", "2026-12-02 00:00", "12-15 18:00,12-29 18:00,01-12 18:00"},
		{"2026-01-31 10:00", "FREQ=MONTHLY", "2026-02-01 00:00", "03-31 10:00,05-31 10:00,07-31 10:00"}, // kurze Monate entfallen
		{"2026-01-13 10:00", "FREQ=MONTHLY;BYDAY=2TU", "2026-02-01 00:00", "02-10 10:00,03-10 10:00,04-14 10:00"},
		{"2026-01-30 10:00", "FREQ=MONTHLY;BYDAY=-1FR", "2026-02-01 00:00", "02-27 10:00,03-27 10:00,04-24 10:00"},
		{"2026-01-31 10:00", "FREQ=MONTHLY;BYMONTHDAY=-1", "2026-02-01 00:00", "02-28 10:00,03-31 10:00,04-30 10:00"},
		{"2024-02-29 08:00", "FREQ=YEARLY", "2025-01-01 00:00", "02-29 08:00,02-29 08:00,02-29 08:00"},
		{"2026-12-01 09:00", "FREQ=DAILY;COUNT=3", "2026-12-01 12:00", "12-02 09:00,12-03 09:00"},
		{"2026-12-01 09:00", "FREQ=DAILY;UNTIL=20261203", "2026-12-01 12:00", "12-02 09:00,12-03 09:00"},
	} {
		l, ok := serie(z(f.beginn), f.regel, nil, z(f.ab), 3)
		var ist []string
		for _, w := range l {
			ist = append(ist, w.Format("01-02 15:04"))
		}
		if !ok || strings.Join(ist, ",") != f.soll {
			t.Errorf("%s: %v %v, soll %s", f.regel, ok, ist, f.soll)
		}
	}
	for _, r := range []string{"", "FREQ=HOURLY", "FREQ=DAILY;INTERVAL=0", "FREQ=MONTHLY;BYSETPOS=1;BYDAY=MO", "FREQ=WEEKLY;BYDAY=XX"} {
		if _, ok := serie(z("2026-12-01 09:00"), r, nil, z("2026-12-01 00:00"), 3); ok {
			t.Errorf("%q angenommen", r)
		}
	}
}

func TestTermineSerie(t *testing.T) {
	jetzt := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	ics := strings.Join([]string{
		"BEGIN:VEVENT", "UID:a", "DTSTART:20261201T090000Z", "RRULE:FREQ=DAILY;COUNT=5", "EXDATE:20261203T090000Z", "SUMMARY:Stand", "END:VEVENT",
		"BEGIN:VEVENT", "UID:a", "RECURRENCE-ID:20261204T090000Z", "DTSTART:20261204T110000Z", "SUMMARY:Stand verschoben", "END:VEVENT",
		"BEGIN:VEVENT", "UID:a", "RECURRENCE-ID:20261205T090000Z", "DTSTART:20261205T090000Z", "STATUS:CANCELLED", "SUMMARY:Stand", "END:VEVENT",
		"BEGIN:VEVENT", "UID:b", "DTSTART:20261202T080000Z", "SUMMARY:Einzeln", "END:VEVENT",
	}, "\r\n")
	var ist []string
	for _, w := range termine(ics, jetzt) {
		ist = append(ist, w.Wert)
	}
	if s := strings.Join(ist, ","); s != "Einzeln,Stand,Stand verschoben" {
		t.Error(s)
	}
}
