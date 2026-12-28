package database

import (
	"bandplan/internal/models"
	"context"
	"database/sql"
	"fmt"
)

func EventsTableGetEventNameAndID(ctx context.Context, db *sql.DB, bandID, userID string) ([]models.Event, error) {
	query := `
		SELECT
			event_id,
			name
		FROM events
		WHERE band_id = $1
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = events.band_id
					AND bm.user_id = $2
			)
		ORDER BY name
	`

	rows, err := db.QueryContext(ctx, query, bandID, userID)
	if err != nil {
		return nil, fmt.Errorf("EventsTableGetEventNameAndID - query:  %w", err)
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var event models.Event
		if err := rows.Scan(&event.EventID, &event.Name); err != nil {
			return nil, fmt.Errorf("EventsTableGetEventNameAndID - scan:  %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("EventsTableGetEventNameAndID - rows:  %w", err)
	}

	return events, nil
}
