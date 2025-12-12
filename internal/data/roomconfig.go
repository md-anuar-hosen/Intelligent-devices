package data

import (
	"database/sql"
	"time"
)

func UpsertRoomConfig(db *sql.DB, cfg *RoomConfig) error {
	query := `
        INSERT INTO room_configs (room_name, target_temperature, max_humidity, light_threshold, updated_at)
        VALUES (?, ?, ?, ?, ?)
        ON CONFLICT(room_name) DO UPDATE SET
            target_temperature = excluded.target_temperature,
            max_humidity = excluded.max_humidity,
            light_threshold = excluded.light_threshold,
            updated_at = excluded.updated_at;
    `
	now := time.Now().UTC()
	cfg.UpdatedAt = now

	result, err := db.Exec(query, cfg.RoomName, cfg.TargetTemperature, cfg.MaxHumidity, cfg.LightThreshold, now.Format(time.RFC3339))
	if err != nil {
		return err
	}

	if id, err := result.LastInsertId(); err == nil && id > 0 {
		cfg.ID = id
	}
	return nil
}

func ListRoomConfigs(db *sql.DB) ([]RoomConfig, error) {
	query := `
        SELECT id, room_name, target_temperature, max_humidity, light_threshold, updated_at
        FROM room_configs
        ORDER BY room_name;
    `
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []RoomConfig

	for rows.Next() {
		var cfg RoomConfig
		var updatedAtStr string
		if err := rows.Scan(&cfg.ID, &cfg.RoomName, &cfg.TargetTemperature, &cfg.MaxHumidity, &cfg.LightThreshold, &updatedAtStr); err != nil {
			return nil, err
		}
		if t, err := time.Parse(time.RFC3339, updatedAtStr); err == nil {
			cfg.UpdatedAt = t
		}
		configs = append(configs, cfg)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return configs, nil
}
