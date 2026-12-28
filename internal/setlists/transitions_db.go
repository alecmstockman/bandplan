package setlists

import (
	"bandplan/internal/models"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func transitionsTableCreateTransition(ctx context.Context, q queryRower, transition models.Transition, bandID, userID string) (models.Transition, error) {

	transitionID := uuid.New().String()

	var newTransition models.Transition

	query := `
	INSERT INTO transitions(
		transition_id,
		band_id,
		title,
		title_slug,
		length_seconds,

		bpm,
		time_signature,
		musical_key,
		tuning,
		capo,

		explicit,
		chords,
		chart_link,
		link_one,
		link_two,

		link_three,
		lyrics,
		notes,
		created_by,
		updated_by
	)
	SELECT
		$1, $2, $3, $4, $5,
		$6, $7, $8, $9, $10,
		$11, $12, $13, $14, $15,
		$16, $17, $18, $19, $20
	FROM band_members bm
	WHERE bm.band_id = $2
		AND bm.user_id = $21
	RETURNING
		id, 
		transition_id,
		band_id,
		title,
		title_slug,
		length_seconds,
		bpm,
		time_signature,
		musical_key,
		tuning,
		capo,
		explicit,
		chords,
		chart_link,
		link_one,
		link_two,
		link_three,
		lyrics,
		notes,
		created_at,
		created_by,
		updated_at,
		updated_by
	`

	err := q.QueryRowContext(
		ctx,
		query,
		transitionID,
		bandID,
		transition.Title,
		transition.Slug,
		transition.LengthSeconds,

		transition.BPM,
		transition.TimeSignature,
		transition.Key,
		transition.Tuning,
		transition.Capo,

		transition.Explicit,
		transition.Chords,
		transition.ChartLink,
		transition.LinkOne,
		transition.LinkTwo,

		transition.LinkThree,
		transition.Lyrics,
		transition.Notes,
		userID,
		userID,
		userID,
	).Scan(
		&newTransition.ID,
		&newTransition.TransitionID,
		&newTransition.BandID,
		&newTransition.Title,
		&newTransition.Slug,
		&newTransition.LengthSeconds,
		&newTransition.BPM,
		&newTransition.TimeSignature,
		&newTransition.Key,
		&newTransition.Tuning,
		&newTransition.Capo,
		&newTransition.Explicit,
		&newTransition.Chords,
		&newTransition.ChartLink,
		&newTransition.LinkOne,
		&newTransition.LinkTwo,
		&newTransition.LinkThree,
		&newTransition.Lyrics,
		&newTransition.Notes,
		&newTransition.CreatedAt,
		&newTransition.CreatedBy,
		&newTransition.UpdatedAt,
		&newTransition.UpdatedBy,
	)

	if err != nil {
		return models.Transition{}, fmt.Errorf("transitionsTableCreateTransition - create transition:  %w", err)
	}

	return newTransition, nil
}

func (s Store) TransitionsTableCreateAndAttachTransition(ctx context.Context, transition models.Transition, setlistID, bandID, userID string) (models.Transition, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Transition{}, fmt.Errorf("TransitionsTableCreateAndAttachTransition - begin transaction:  %w", err)
	}
	defer tx.Rollback()

	if err := lockAuthorizedSetlist(ctx, tx, setlistID, bandID, userID); err != nil {
		return models.Transition{}, err
	}

	newTransition, err := transitionsTableCreateTransition(ctx, tx, transition, bandID, userID)
	if err != nil {
		return models.Transition{}, err
	}

	if _, err := setlistItemsTableSaveItem(
		ctx,
		tx,
		models.SetlistItemTransition,
		newTransition.TransitionID,
		bandID,
		userID,
		setlistID,
	); err != nil {
		return models.Transition{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Transition{}, fmt.Errorf("TransitionsTableCreateAndAttachTransition - commit transaction:  %w", err)
	}

	return newTransition, nil
}

func (s Store) TransitionsTableGetTransitionByID(ctx context.Context, transitionID, bandID, userID string) (models.Transition, error) {

	query := `
	SELECT
		id, 
		transition_id,
		band_id,

		title,
		title_slug,

		length_seconds,
		bpm,
		time_signature,
		musical_key,
		tuning,
		capo,

		explicit, 
		chords,
		chart_link,

		COALESCE(link_one, ''),
		COALESCE(link_two, ''),
		COALESCE(link_three, ''),

		lyrics,
		notes,

		created_at,
		created_by,
		updated_at,
		updated_by
	FROM transitions
	WHERE transition_id = $1
		AND band_id = $2
		AND EXISTS (
			SELECT 1
			FROM band_members bm
			WHERE bm.band_id = transitions.band_id
				AND bm.user_id = $3
		)
	`

	var transition models.Transition

	err := s.db.QueryRowContext(ctx, query, transitionID, bandID, userID).Scan(
		&transition.ID,
		&transition.TransitionID,
		&transition.BandID,

		&transition.Title,
		&transition.Slug,
		&transition.LengthSeconds,
		&transition.BPM,
		&transition.TimeSignature,
		&transition.Key,
		&transition.Tuning,
		&transition.Capo,

		&transition.Explicit,
		&transition.Chords,
		&transition.ChartLink,

		&transition.LinkOne,
		&transition.LinkTwo,
		&transition.LinkThree,

		&transition.Lyrics,
		&transition.Notes,

		&transition.CreatedAt,
		&transition.CreatedBy,
		&transition.UpdatedAt,
		&transition.UpdatedBy,
	)
	if err != nil {
		return models.Transition{}, fmt.Errorf("TransitionsTableGetTransitionByID - get transition:  %w", err)
	}

	return transition, nil
}

func (s Store) TransitionsTableUpdateTransition(ctx context.Context, transition models.Transition, bandID, userID string) (bool, error) {

	query := `
		UPDATE transitions
		SET
			title = $1,
			title_slug = $2,
			length_seconds = $3,
			bpm = $4,
			time_signature = $5,
			musical_key = $6,
			tuning = $7,
			capo = $8,
			explicit = $9,
			link_one = $10,
			lyrics = $11,
			notes = $12,
			updated_at = CURRENT_TIMESTAMP,
			updated_by = $13
		WHERE transition_id = $14
			AND band_id = $15
			AND EXISTS (
				SELECT 1
				FROM band_members bm
				WHERE bm.band_id = transitions.band_id
					AND bm.user_id = $16
			)
	`

	result, err := s.db.ExecContext(
		ctx,
		query,
		transition.Title,
		transition.Slug,
		transition.LengthSeconds,
		transition.BPM,
		transition.TimeSignature,
		transition.Key,
		transition.Tuning,
		transition.Capo,
		transition.Explicit,
		transition.LinkOne,
		transition.Lyrics,
		transition.Notes,
		userID,
		transition.TransitionID,
		bandID,
		userID,
	)
	if err != nil {
		return false, fmt.Errorf("TransitionsTableUpdateTransition - update transition:  %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("TransitionsTableUpdateTransition - confirm transition update:  %w", err)
	}

	return rowsAffected == 1, nil
}
