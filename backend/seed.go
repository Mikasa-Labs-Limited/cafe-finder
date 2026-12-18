package main

import "gorm.io/gorm"

// sc builds a seed cafe. wk = weekend opening hour (0 = same as weekdays), closed = weekday index closed all day (-1 = none).
func sc(name, area string, lat, lng, rating float64, reviews int, open, close, wk float64, closed int, phone, pid string, tags ...string) Cafe {
	var h Hours
	for d := 0; d < 7; d++ {
		o := open
		if (d == 0 || d == 6) && wk > 0 {
			o = wk
		}
		h[d] = [2]float64{o, close}
		if d == closed {
			h[d] = [2]float64{-1, -1}
		}
	}
	return Cafe{PlaceID: pid, Name: name, Area: area, Lat: lat, Lng: lng, Rating: rating, Reviews: reviews, Phone: phone, Tags: tags, Hours: h}
}

// seedIfEmpty loads a December 2026 snapshot of Nairobi cafes so the app works without a Google key.
func seedIfEmpty(db *gorm.DB) error {
	var n int64
	if err := db.Model(&Cafe{}).Count(&n).Error; err != nil || n > 0 {
		return err
	}
	cafes := []Cafe{
		sc("Connect Coffee Roasters", "Kilimani", -1.27207, 36.80645, 4.6, 1684, 8, 18.5, 9, -1, "+254748812404", "ChIJ2W780zkXLxgRWzLpqTSru1E", "Specialty coffee", "Work-friendly"),
		sc("Sacred Mill Coffee Roasters", "Westlands", -1.25528, 36.79995, 4.5, 112, 7, 20, 0, -1, "+254716790689", "ChIJodoJlLoXLxgRVOrFAdPEHqY", "Specialty coffee", "Work-friendly"),
		sc("Sip Spell Coffee Co.", "Kilimani", -1.2672, 36.80859, 4.9, 50, 7, 19, 0, -1, "+254769554567", "ChIJK99ZGOcXLxgR2ktF7oo6Dj4", "Vegetarian", "Specialty coffee"),
		sc("Biscotti Cafe", "Westlands", -1.26366, 36.805, 4.5, 352, 8, 23, 0, -1, "+254116000026", "ChIJ9T9nbOIXLxgRuRRZ17w5zF0", "Brunch", "Late"),
		sc("Kesh Kesh Coffee Roasters", "Kilimani", -1.29204, 36.79059, 4.5, 1045, 7, 21, 0, -1, "+254724131700", "ChIJH6Vsm6MQLxgR7DPkgfyCwOQ", "Specialty coffee", "Garden", "Work-friendly"),
		sc("Cafe Kaya", "Westlands", -1.26411, 36.80081, 4.4, 744, 9, 22, 0, -1, "+254710767717", "ChIJ_4NHEksXLxgR8hJAJIqE2CA", "Late", "Cocktails"),
		sc("Rumi Cafe Kilimani", "Kilimani", -1.29066, 36.79096, 4.9, 141, 8, 22, 0, -1, "+254726639154", "ChIJmRySymQRLxgRqQfZWF8V27E", "Work-friendly", "Late"),
		sc("Mode Cafe", "Kilimani", -1.29711, 36.78202, 4.8, 1069, 8, 22, 0, -1, "+254769563589", "ChIJtbjcWl4RLxgR-lBmllcJyrs", "Brunch", "Late"),
		sc("Kahvalti Café", "Kilimani", -1.28865, 36.79132, 4.7, 927, 8, 22, 0, -1, "+254793333000", "ChIJiQkvBnERLxgRKTNVl0yMWng", "Brunch", "Late"),
		sc("Zarda Café", "Kilimani", -1.29092, 36.79059, 4.9, 358, 9, 21, 0, 1, "+254793296606", "ChIJK0w4C1gXLxgRVSAYcfgw96Q", "Swahili food", "Late"),
		sc("Artisan Blend Kilimani", "Kilimani", -1.28652, 36.78957, 4.5, 227, 6, 24, 0, -1, "+254116299919", "ChIJw4cM1QsRLxgRmnQnf02SpaY", "Work-friendly", "Late"),
		sc("The Coffee Heist", "Kilimani", -1.29178, 36.78898, 4.8, 46, 8.5, 24, 0, -1, "+254758226666", "ChIJUzcwPgARLxgREHKq_EjeLe0", "Late", "Specialty coffee"),
		sc("Le Grenier à Pain", "Westlands", -1.26985, 36.7974, 4.5, 2432, 7, 19, 0, -1, "+254799848118", "ChIJ6_qAVjQXLxgRpF5Ut3mo4TM", "Bakery", "Work-friendly", "Brunch"),
		sc("Stream Coffee", "Gigiri", -1.22932, 36.80739, 4.7, 50, 7, 20.5, 0, -1, "+254748887856", "ChIJnd3bgEgXLxgRnUgkHjOnAcU", "Specialty coffee", "Garden", "Work-friendly"),
		sc("Tin Roof Café", "Karen", -1.31805, 36.70407, 4.3, 623, 7.25, 18, 0, -1, "+254748259066", "ChIJI9-zoBkFLxgRFkor47G2ky0", "Garden", "Brunch", "Family"),
		sc("Spring Valley Coffee", "Karen", -1.34837, 36.70574, 4.6, 66, 7.5, 18, 0, -1, "+254704709709", "ChIJPcSKGqIbLxgRym78IvisccE", "Specialty coffee", "Garden"),
		sc("Matbronze Cafe", "Karen", -1.36614, 36.74696, 4.6, 1083, 8, 17, 0, -1, "+254704690162", "ChIJgxSAABsFLxgRCd-5V6TJLAE", "Garden", "Art gallery", "Brunch"),
		sc("Hatton's Lounge", "Karen", -1.34598, 36.71416, 4.4, 76, 0, 24, 0, -1, "+254711579001", "ChIJu45v26cFLxgRmBn0ty1KTic", "Garden", "Upscale"),
	}
	return db.Create(&cafes).Error
}
