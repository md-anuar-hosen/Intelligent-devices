package data

import "time"

type SmartReading struct {
	ID             int64     `json:"id"`
	RoomName       string    `json:"room_name"`
	Temperature    float64   `json:"temperature"`
	Humidity       float64   `json:"humidity"`
	LightLevel     float64   `json:"light_level"`
	MotionDetected bool      `json:"motion_detected"`
	CreatedAt      time.Time `json:"created_at"`
}

type RoomConfig struct {
	ID               int64     `json:"id"`
	RoomName         string    `json:"room_name"`
	TargetTemperature float64  `json:"target_temperature"`
	MaxHumidity      float64   `json:"max_humidity"`
	LightThreshold   float64   `json:"light_threshold"`
	UpdatedAt        time.Time `json:"updated_at"`
}
