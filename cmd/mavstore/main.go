package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"mavstore/api"
	"mavstore/internal/storage"
)

func main() {
	// flags
	selfTest := flag.Bool("selftest", false, "Run self-test before starting server")
	verbose := flag.Bool("verbose", false, "Enable verbose output for self-test")
	flag.Parse()

	db, err := storage.NewDB("mavstore.db")
	if err != nil {
		log.Fatal("failed to init DB:", err)
	}

	vh := &api.VehicleHandler{DB: db}
	sh := &api.SessionHandler{DB: db}
	th := &api.TelemetryHandler{DB: db}
	tlh := &api.TlogHandler{DB: db}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// endpoints
	r.Post("/vehicles", vh.CreateVehicle)
	r.Get("/vehicles", vh.ListVehicles)
	r.Get("/vehicles/{id}", vh.GetVehicle)
	r.Put("/vehicles/{id}", vh.UpdateVehicle)
	r.Delete("/vehicles/{id}", vh.DeleteVehicle)

	r.Post("/vehicles/{id}/sessions", sh.CreateSession)
	r.Get("/vehicles/{id}/sessions", sh.GetSessionsForVehicle)
	r.Get("/sessions/{id}", sh.GetSession)
	r.Put("/sessions/{id}", sh.UpdateSession)
	r.Delete("/sessions/{id}", sh.DeleteSession)
	r.Get("/sessions/{id}/metrics", sh.GetSessionMetrics)

	r.Post("/sessions/{id}/tlog", tlh.UploadTlog)
	r.Get("/sessions/{id}/telemetry", th.GetTelemetry)

	// optional self-test
	if *selfTest {
		log.Println("Running self-test sequence...")
		if err := RunSelfTest(r, *verbose); err != nil {
			log.Fatalf("Self-test failed: %v", err)
		}
		log.Println("Self-test passed successfully")
	}

	// start server
	log.Println("Mav-Store API listening on :8080")
	http.ListenAndServe(":8080", r)
}
