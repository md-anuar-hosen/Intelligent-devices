package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("/v1/health", app.healthCheckHandler)

	// Smart readings endpoints
	mux.HandleFunc("/v1/readings", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.requireBasicAuth(app.listSmartReadingsHandler)(w, r)
		case http.MethodPost:
			app.requireBasicAuth(app.createSmartReadingHandler)(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	// Room configs endpoints
	mux.HandleFunc("/v1/room-configs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			app.requireBasicAuth(app.listRoomConfigsHandler)(w, r)
		case http.MethodPost:
			app.requireBasicAuth(app.createOrUpdateRoomConfigHandler)(w, r)
		default:
			http.NotFound(w, r)
		}
	})

	return app.logRequests(mux)
}
