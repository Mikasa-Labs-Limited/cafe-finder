package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Config struct {
	Port, DatabaseURL, FrontendOrigin, MapsKey, AdminToken string
}

type App struct {
	db  *gorm.DB
	cfg Config
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// GET /api/cafes?q=&area=&tag=&open=true&sort=rating|reviews|near&lat=&lng=
func (a *App) listCafes(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query()
	tx := a.db.Model(&Cafe{})
	if s := strings.ToLower(strings.TrimSpace(p.Get("q"))); s != "" {
		like := "%" + s + "%"
		tx = tx.Where("LOWER(name) LIKE ? OR LOWER(area) LIKE ? OR LOWER(tags::text) LIKE ?", like, like, like)
	}
	if v := p.Get("area"); v != "" {
		tx = tx.Where("area = ?", v)
	}
	if v := p.Get("tag"); v != "" {
		tx = tx.Where("tags::text LIKE ?", `%"`+v+`"%`)
	}
	var cafes []Cafe
	if err := tx.Find(&cafes).Error; err != nil {
		httpErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	lat, e1 := strconv.ParseFloat(p.Get("lat"), 64)
	lng, e2 := strconv.ParseFloat(p.Get("lng"), 64)
	hasPos := e1 == nil && e2 == nil
	now := time.Now()
	out := make([]CafeView, 0, len(cafes))
	for _, c := range cafes {
		open, status := openStatus(c.Hours, now)
		if p.Get("open") == "true" && !open {
			continue
		}
		v := CafeView{Cafe: c, OpenNow: open, Status: status}
		if v.Tags == nil {
			v.Tags = []string{}
		}
		if hasPos {
			d := haversineKm(lat, lng, c.Lat, c.Lng)
			v.DistanceKm = &d
		}
		out = append(out, v)
	}
	mode := p.Get("sort")
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch {
		case mode == "near" && hasPos:
			return *a.DistanceKm < *b.DistanceKm
		case mode == "reviews":
			return a.Reviews > b.Reviews
		}
		if a.Rating != b.Rating {
			return a.Rating > b.Rating
		}
		return a.Reviews > b.Reviews
	})
	writeJSON(w, http.StatusOK, out)
}

// GET /api/meta returns the distinct areas and tags for filter UIs.
func (a *App) meta(w http.ResponseWriter, _ *http.Request) {
	var cafes []Cafe
	if err := a.db.Select("area", "tags").Find(&cafes).Error; err != nil {
		httpErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	areas, tags := map[string]bool{}, map[string]bool{}
	for _, c := range cafes {
		if c.Area != "" {
			areas[c.Area] = true
		}
		for _, t := range c.Tags {
			tags[t] = true
		}
	}
	keys := func(m map[string]bool) []string {
		s := make([]string, 0, len(m))
		for k := range m {
			s = append(s, k)
		}
		sort.Strings(s)
		return s
	}
	writeJSON(w, http.StatusOK, map[string][]string{"areas": keys(areas), "tags": keys(tags)})
}

// POST /api/admin/sync {"query":"coffee shops Karen Nairobi","area":"Karen"}  (Authorization: Bearer ADMIN_TOKEN)
func (a *App) syncPlaces(w http.ResponseWriter, r *http.Request) {
	if a.cfg.AdminToken == "" || r.Header.Get("Authorization") != "Bearer "+a.cfg.AdminToken {
		httpErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if a.cfg.MapsKey == "" {
		httpErr(w, http.StatusBadRequest, "GOOGLE_MAPS_API_KEY is not set")
		return
	}
	var in struct {
		Query string `json:"query"`
		Area  string `json:"area"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Query) == "" {
		httpErr(w, http.StatusBadRequest, `body must be {"query": "...", "area": "..."}`)
		return
	}
	if in.Area == "" {
		in.Area = "Nairobi"
	}
	cafes, err := fetchPlaces(r.Context(), a.cfg.MapsKey, in.Query)
	if err != nil {
		httpErr(w, http.StatusBadGateway, err.Error())
		return
	}
	if len(cafes) == 0 {
		writeJSON(w, http.StatusOK, map[string]int{"synced": 0})
		return
	}
	for i := range cafes {
		cafes[i].Area = in.Area
		cafes[i].Tags = []string{"Cafe"}
	}
	err = a.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "place_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "address", "lat", "lng", "rating", "reviews", "phone", "hours", "updated_at"}),
	}).Create(&cafes).Error
	if err != nil {
		httpErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"synced": len(cafes)})
}
