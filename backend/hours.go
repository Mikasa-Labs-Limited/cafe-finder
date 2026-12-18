package main

import (
	"fmt"
	"math"
	"time"
)

var nairobi = time.FixedZone("EAT", 3*3600)

func fmtHour(h float64) string {
	for h >= 24 {
		h -= 24
	}
	hh := int(h)
	mm := int((h-float64(hh))*60 + 0.5)
	if mm == 60 {
		hh++
		mm = 0
	}
	suffix := "am"
	if hh%24 >= 12 {
		suffix = "pm"
	}
	h12 := hh % 12
	if h12 == 0 {
		h12 = 12
	}
	if mm == 0 {
		return fmt.Sprintf("%d%s", h12, suffix)
	}
	return fmt.Sprintf("%d:%02d%s", h12, mm, suffix)
}

func openStatus(h Hours, now time.Time) (bool, string) {
	now = now.In(nairobi)
	day := int(now.Weekday())
	hr := float64(now.Hour()) + float64(now.Minute())/60
	if t := h[day]; t[0] >= 0 && hr >= t[0] && hr < t[1] {
		if t[0] == 0 && t[1] == 24 {
			return true, "Open 24 hours"
		}
		return true, "Open · closes " + fmtHour(t[1])
	}
	if p := h[(day+6)%7]; p[0] >= 0 && p[1] > 24 && hr < p[1]-24 {
		return true, "Open · closes " + fmtHour(p[1])
	}
	if t := h[day]; t[0] >= 0 && hr < t[0] {
		return false, "Closed · opens " + fmtHour(t[0])
	}
	for i := 1; i <= 7; i++ {
		d := (day + i) % 7
		if h[d][0] >= 0 {
			if i == 1 {
				return false, "Closed · opens tomorrow " + fmtHour(h[d][0])
			}
			return false, "Closed · opens " + time.Weekday(d).String()[:3] + " " + fmtHour(h[d][0])
		}
	}
	return false, "Closed"
}

func haversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const r = math.Pi / 180
	dLat, dLng := (lat2-lat1)*r, (lng2-lng1)*r
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*r)*math.Cos(lat2*r)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 12742 * math.Asin(math.Sqrt(a))
}
