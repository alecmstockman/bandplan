package setlists

import (
	"bandplan/internal/models"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (s Store) BreaksTableCreateBreak(ctx context.Context, breakItem models.Break) (models.Break, error) {

	breakID := uuid.New().String()

	var newBreak models.Break

	query := `
		INSERT INTO breaks (
			break_id,
			band_id,
			title,
			title_slug,
			notes,
			length_seconds,
			link_one,
			link_two,
			created_by,
			updated_by
		)
		VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10
		)
		RETURNING
			id,
			break_id,
			band_id,
			title,
			title_slug,
			notes,
			length_seconds,
			link_one,
			link_two,
			created_at,
			created_by,
			updated_at,
			updated_by
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		breakID,
		breakItem.BandID,
		breakItem.Title,
		breakItem.Slug,
		breakItem.Notes,
		breakItem.LengthSeconds,
		breakItem.LinkOne,
		breakItem.LinkTwo,
		breakItem.CreatedBy,
		breakItem.UpdatedBy,
	).Scan(
		&newBreak.ID,
		&newBreak.BreakID,
		&newBreak.BandID,
		&newBreak.Title,
		&newBreak.Slug,
		&newBreak.Notes,
		&newBreak.LengthSeconds,
		&newBreak.LinkOne,
		&newBreak.LinkTwo,
		&newBreak.CreatedAt,
		&newBreak.CreatedBy,
		&newBreak.UpdatedAt,
		&newBreak.UpdatedBy,
	)
	if err != nil {
		return models.Break{}, fmt.Errorf("BreaksTableCreateBreak - create break:  %w", err)
	}

	return newBreak, nil
}

func (s Store) BreaksTableDeleteBreak(ctx context.Context, breakID, bandID string) error {

	query := `
	DELETE FROM breaks
	WHERE break_id = $1
		AND band_id = $2
	`

	_, err := s.db.ExecContext(ctx, query, breakID, bandID)
	if err != nil {
		return fmt.Errorf("BreaksTableDeleteBreak - delete break:  %w", err)
	}
	return nil
}

func (s Store) BreaksTableGetBreakByID(ctx context.Context, breakID string, bandID string) (models.Break, error) {

	query := `
	SELECT 
		id,
		break_id,
		band_id,
		title,
		title_slug,
		notes,
		length_seconds,
		link_one,
		link_two,
		created_at,
		created_by,
		updated_at,
		updated_by
	FROM breaks
	WHERE break_id = $1
		AND band_id = $2
	`

	var breakItem models.Break

	err := s.db.QueryRowContext(ctx, query, breakID, bandID).Scan(
		&breakItem.ID,
		&breakItem.BreakID,
		&breakItem.BandID,
		&breakItem.Title,
		&breakItem.Slug,
		&breakItem.Notes,
		&breakItem.LengthSeconds,
		&breakItem.LinkOne,
		&breakItem.LinkTwo,
		&breakItem.CreatedAt,
		&breakItem.CreatedBy,
		&breakItem.UpdatedAt,
		&breakItem.UpdatedBy,
	)
	if err != nil {
		return models.Break{}, fmt.Errorf("BreaksTableGetBreakByID - get break:  %w", err)
	}

	return breakItem, nil
}

func (s Store) BreaksTableUpdateBreak(ctx context.Context, breakItem models.Break) (bool, error) {

	query := `
		UPDATE breaks
		SET
			title = $1,
			title_slug = $2,
			length_seconds = $3,
			notes = $4,
			link_one = $5,
			link_two = $6,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $7
		WHERE break_id = $8
			AND band_id = $9
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		breakItem.Title,
		breakItem.Slug,
		breakItem.LengthSeconds,
		breakItem.Notes,
		breakItem.LinkOne,
		breakItem.LinkTwo,
		breakItem.UpdatedBy,
		breakItem.BreakID,
		breakItem.BandID,
	)
	if err != nil {
		return false, fmt.Errorf("BreaksTableUpdateBreak - update break:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("BreaksTableUpdateBreak - confirm break update:  %w", err)
	}

	return rowsAffected == 1, nil
}
