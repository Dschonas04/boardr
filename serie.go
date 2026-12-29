package main

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

var icsTage = map[string]time.Weekday{"SU": time.Sunday, "MO": time.Monday, "TU": time.Tuesday,
	"WE": time.Wednesday, "TH": time.Thursday, "FR": time.Friday, "SA": time.Saturday}

type serienTag struct {
	n   int // der wievielte im Monat, negativ von hinten, 0 jeder
	tag time.Weekday
}

// serie rechnet eine Wiederholung nach RFC 5545 aus: höchstens anzahl Termine
// nach ab. Gerechnet wird in der Ortszeit des Beginns, 9 Uhr bleibt also über
// die Zeitumstellung 9 Uhr. Kennt sie einen Teil der Regel nicht, ist ok falsch.
func serie(beginn time.Time, regel string, ohne []int64, ab time.Time, anzahl int) (raus []time.Time, ok bool) {
	var freq string
	jede, hoechstens, wochenstart := 1, 0, time.Monday
	var bis time.Time
	var tage []serienTag
	var monatstage []int
	for _, teil := range strings.Split(strings.TrimSpace(regel), ";") {
		k, w, _ := strings.Cut(teil, "=")
		var err error
		switch k {
		case "FREQ":
			freq = w
		case "INTERVAL":
			jede, err = strconv.Atoi(w)
			if jede < 1 {
				return nil, false
			}
		case "COUNT":
			hoechstens, err = strconv.Atoi(w)
			if hoechstens < 1 {
				return nil, false
			}
		case "UNTIL":
			u, ganz, gut := icsZeit("", w)
			if !gut {
				return nil, false
			}
			if ganz {
				u = time.Date(u.Year(), u.Month(), u.Day(), 23, 59, 59, 0, beginn.Location())
			}
			bis = u
		case "WKST":
			t, da := icsTage[w]
			if !da {
				return nil, false
			}
			wochenstart = t
		case "BYDAY":
			for _, e := range strings.Split(w, ",") {
				if len(e) < 2 {
					return nil, false
				}
				t, da := icsTage[e[len(e)-2:]]
				n := 0
				if v := e[:len(e)-2]; v != "" {
					n, err = strconv.Atoi(v)
				}
				if !da || err != nil {
					return nil, false
				}
				tage = append(tage, serienTag{n, t})
			}
		case "BYMONTHDAY":
			for _, e := range strings.Split(w, ",") {
				n, err := strconv.Atoi(e)
				if err != nil || n == 0 {
					return nil, false
				}
				monatstage = append(monatstage, n)
			}
		case "BYMONTH":
			// Kalender schreiben ihn bei Jahresserien mit, dort sagt er nichts Neues.
			if w != strconv.Itoa(int(beginn.Month())) {
				return nil, false
			}
			if freq != "YEARLY" {
				return nil, false
			}
		default:
			return nil, false
		}
		if err != nil {
			return nil, false
		}
	}
	if len(monatstage) > 0 && (len(tage) > 0 || freq == "DAILY" || freq == "WEEKLY") {
		return nil, false
	}

	h, m, s := beginn.Clock()
	tag := func(j int, mo time.Month, t int) time.Time {
		return time.Date(j, mo, t, h, m, s, 0, beginn.Location())
	}
	j0, m0, t0 := beginn.Date()
	imMonat := func(j int, mo time.Month) (l []time.Time) {
		letzter := time.Date(j, mo+1, 0, 0, 0, 0, 0, time.UTC).Day()
		for t := 1; t <= letzter; t++ {
			w := time.Date(j, mo, t, 0, 0, 0, 0, time.UTC).Weekday()
			passt := len(tage) == 0 && len(monatstage) == 0 && t == t0
			for _, d := range tage {
				passt = passt || d.tag == w && (d.n == 0 || d.n == (t-1)/7+1 || d.n == -((letzter-t)/7+1))
			}
			for _, n := range monatstage {
				passt = passt || n == t || n == t-letzter-1
			}
			if passt {
				l = append(l, tag(j, mo, t))
			}
		}
		return l
	}
	gezaehlt := 0
	for i := 0; i < 40000; i += jede {
		var l []time.Time
		switch freq {
		case "DAILY":
			w := tag(j0, m0, t0+i)
			if len(tage) == 0 || slices.ContainsFunc(tage, func(d serienTag) bool { return d.tag == w.Weekday() }) {
				l = []time.Time{w}
			}
		case "WEEKLY":
			vorn := t0 - (int(beginn.Weekday())-int(wochenstart)+7)%7 + 7*i
			for k := range 7 {
				w := tag(j0, m0, vorn+k)
				if len(tage) == 0 && w.Weekday() == beginn.Weekday() || slices.ContainsFunc(tage, func(d serienTag) bool { return d.tag == w.Weekday() }) {
					l = append(l, w)
				}
			}
		case "MONTHLY":
			e := time.Date(j0, m0+time.Month(i), 1, 0, 0, 0, 0, time.UTC)
			l = imMonat(e.Year(), e.Month())
		case "YEARLY":
			if j0+i > 9999 {
				return raus, true
			}
			l = imMonat(j0+i, m0)
		default:
			return nil, false
		}
		for _, w := range l {
			if w.Before(beginn) {
				continue
			}
			gezaehlt++
			if hoechstens > 0 && gezaehlt > hoechstens || !bis.IsZero() && w.After(bis) {
				return raus, true
			}
			if w.After(ab) && !slices.Contains(ohne, w.Unix()) {
				if raus = append(raus, w); len(raus) == anzahl {
					return raus, true
				}
			}
		}
	}
	return raus, true
}
