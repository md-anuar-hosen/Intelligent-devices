package main

import (
	"encoding/json"
	"net/http"

	"smartroomapi/internal/data"
	"smartroomapi/internal/validator"
)

// POST /v1/room-configs
func (app *application) createOrUpdateRoomConfigHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RoomName          string  `json:"room_name"`
		TargetTemperature float64 `json:"target_temperature"`
		MaxHumidity       float64 `json:"max_humidity"`
		LightThreshold    float64 `json:"light_threshold"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	v := validator.New()
	v.Check(input.RoomName != "", "room_name", "must be provided")
	v.Check(input.TargetTemperature >= 10 && input.TargetTemperature <= 30, "target_temperature", "must be between 10 and 30")
	v.Check(input.MaxHumidity >= 20 && input.MaxHumidity <= 80, "max_humidity", "must be between 20 and 80")
	v.Check(input.LightThreshold >= 0, "light_threshold", "must be zero or positive")

	if !v.Valid() {
		validationErrorResponse(w, v.Errors)
		return
	}

	cfg := &data.RoomConfig{
		RoomName:          input.RoomName,
		TargetTemperature: input.TargetTemperature,
		MaxHumidity:       input.MaxHumidity,
		LightThreshold:    input.LightThreshold,
	}

	if err := data.UpsertRoomConfig(app.db, cfg); err != nil {
		app.serverErrorResponse(w, err)
		return
	}

	writeJSON(w, http.StatusOK, cfg, nil)
}

// GET /v1/room-configs
func (app *application) listRoomConfigsHandler(w http.ResponseWriter, r *http.Request) {
	configs, err := data.ListRoomConfigs(app.db)
	if err != nil {
		app.serverErrorResponse(w, err)
		return
	}

	writeJSON(w, http.StatusOK, configs, nil)
}
