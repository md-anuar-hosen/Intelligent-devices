package main

import (
	"encoding/json"
	"net/http"
	"time"

	"smartroomapi/internal/data"
	"smartroomapi/internal/validator"
)

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	env := map[string]string{
		"status": "available",
		"system": "SmartRoom API",
	}
	writeJSON(w, http.StatusOK, env, nil)
}

func (app *application) createSmartReadingHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		RoomName       string  `json:"room_name"`
		Temperature    float64 `json:"temperature"`
		Humidity       float64 `json:"humidity"`
		LightLevel     float64 `json:"light_level"`
		MotionDetected bool    `json:"motion_detected"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errorResponse(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	v := validator.New()
	v.Check(input.RoomName != "", "room_name", "must be provided")
	v.Check(input.Temperature >= -40 && input.Temperature <= 85, "temperature", "must be between -40 and 85")
	v.Check(input.Humidity >= 0 && input.Humidity <= 100, "humidity", "must be between 0 and 100")
	v.Check(input.LightLevel >= 0, "light_level", "must be zero or positive")

	if !v.Valid() {
		validationErrorResponse(w, v.Errors)
		return
	}

	reading := &data.SmartReading{
		RoomName:       input.RoomName,
		Temperature:    input.Temperature,
		Humidity:       input.Humidity,
		LightLevel:     input.LightLevel,
		MotionDetected: input.MotionDetected,
		CreatedAt:      time.Now().UTC(),
	}

	if err := data.InsertSmartReading(app.db, reading); err != nil {
		app.serverErrorResponse(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, reading, nil)
}

func (app *application) listSmartReadingsHandler(w http.ResponseWriter, r *http.Request) {
	readings, err := data.ListSmartReadings(app.db)
	if err != nil {
		app.serverErrorResponse(w, err)
		return
	}

	writeJSON(w, http.StatusOK, readings, nil)
}
