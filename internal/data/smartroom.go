package data

import (
	"database/sql"
	"time"
)

func InsertSmartReading(db *sql.DB, r *SmartReading) error {
	query := `
		INSERT INTO smart_readings (room_name, temperature, humidity, light_level, motion_detected, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	now := time.Now().UTC()
	result, err := db.Exec(query, r.RoomName, r.Temperature, r.Humidity, r.LightLevel, boolToInt(r.MotionDetected), now.Format(time.RFC3339))
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err == nil {
		r.ID = id
	}
	r.CreatedAt = now
	return nil
}

func ListSmartReadings(db *sql.DB) ([]SmartReading, error) {
	query := `
		SELECT id, room_name, temperature, humidity, light_level, motion_detected, created_at
		FROM smart_readings
		ORDER BY created_at DESC
		LIMIT 200
	`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []SmartReading

	for rows.Next() {
		var r SmartReading
		var createdAtStr string
		var motionInt int
		if err := rows.Scan(&r.ID, &r.RoomName, &r.Temperature, &r.Humidity, &r.LightLevel, &motionInt, &createdAtStr); err != nil {
			return nil, err
		}
		r.MotionDetected = motionInt == 1

		if t, err := time.Parse(time.RFC3339, createdAtStr); err == nil {
			r.CreatedAt = t
		}
		readings = append(readings, r)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return readings, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
