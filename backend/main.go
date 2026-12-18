package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	cfg := Config{
		Port:           env("PORT", "8080"),
		DatabaseURL:    env("DATABASE_URL", "postgres://cafe:cafe@localhost:55432/cafefinder?sslmode=disable"),
		FrontendOrigin: env("FRONTEND_ORIGIN", "http://localhost:3000"),
		MapsKey:        os.Getenv("GOOGLE_MAPS_API_KEY"),
		AdminToken:     env("ADMIN_TOKEN", "dev-admin"),
	}

	var db *gorm.DB
	var err error
	for i := 1; i <= 30; i++ { // wait for Postgres to come up
		if db, err = gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{}); err == nil {
			break
		}
		log.Printf("database not ready (%d/30): %v", i, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(&Cafe{}); err != nil {
		log.Fatal(err)
	}
	if err := seedIfEmpty(db); err != nil {
		log.Fatal(err)
	}

	app := &App{db: db, cfg: cfg}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/cafes", app.listCafes)
	mux.HandleFunc("GET /api/meta", app.meta)
	mux.HandleFunc("POST /api/admin/sync", app.syncPlaces)

	log.Printf("Cafe Finder API listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, cors(cfg.FrontendOrigin, mux)))
}
