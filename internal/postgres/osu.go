package postgres

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/LeezyWannaFall/WorstProgress/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrCardNotFound error = errors.New("Card not found")

// 1. NewCard
func (s *Store) NewOsuMapCard(ctx context.Context, name, desc, problems string, mapID, miss int, fc bool) error {
	query := `
		INSERT INTO osumap_cards (id, name, map_id, full_combo, miss, description, problems)
		VALUES($1, $2, $3, $4, $5, $6, $7)
	`

	id := pgtype.UUID{Bytes: uuid.New(), Valid: true}
	_, err := s.db.Exec(ctx, query, id, name, mapID, fc, miss, desc, problems)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	return nil
}

// 2. UpdateCard
func (s *Store) UpdateOsuMapCard(ctx context.Context, id uuid.UUID, newCard model.OsuMapCard) error {
	query := `
		UPDATE osumap_cards
		SET name = $2,
			map_id = $3,
			full_combo = $4,
			miss = $5,
			description = $6,
			problems = $7,
			updated_at = NOW()
		WHERE id = $1
	`

	tag, err := s.db.Exec(
		ctx, 
		query, 
		id, 
		newCard.Name, 
		newCard.MapID, 
		newCard.FullCombo, 
		newCard.Miss, 
		newCard.Description,
		newCard.Problems,
	)
	
	if err != nil {
		return fmt.Errorf("query execution: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrCardNotFound
	}

	return nil
}

// 3. DeleteCard
func (s *Store) DeleteOsuMapCard(ctx context.Context, id uuid.UUID) error {
	query := `
        DELETE FROM osumap_cards
        WHERE id = $1
    `
	
    tag, err := s.db.Exec(ctx, query, id)
    if err != nil {
        return fmt.Errorf("execution query: %w", err)
    }
	
    if tag.RowsAffected() == 0 {
        return ErrCardNotFound
    }
	
    return nil
}

// 4. ListOfCards
func (s *Store) ListOfCards(ctx context.Context) ([]model.OsuMapCard, error) {
	query := `
		SELECT id, 
			name, 
			map_id, 
			full_combo, 
			miss, 
			description, 
			problems, 
			created_at,
			updated_at
		FROM osumap_cards
	`
	
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("select rows from osu: %w", err)
	}
	defer rows.Close()

	var cards []model.OsuMapCard
	for rows.Next() {
		card, err := scanOsuMapCard(rows)
		if err != nil {
			return nil, fmt.Errorf("scan rows: %w", err)
		}
		cards = append(cards, card)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("rows: %w", rows.Err())
	}

	return cards, nil
}

// 5. GetCard
func (s *Store) GetOsuMapCard(ctx context.Context, id uuid.UUID) (model.OsuMapCard, error) {
	query := `
		SELECT
			id, 
			name, 
			map_id, 
			full_combo, 
			miss, 
			description, 
			problems, 
			created_at,
			updated_at
		FROM osumap_cards
		WHERE id = $1
	`

	card, err := scanOsuMapCard(s.db.QueryRow(ctx, query, pgtype.UUID{Bytes: id, Valid: true}))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.OsuMapCard{}, ErrCardNotFound
	}
	
	if err != nil {
		return model.OsuMapCard{}, fmt.Errorf("scan row: %w", err)
	}

	return card, nil 
}

func scanOsuMapCard(row pgx.Row) (model.OsuMapCard, error) {
	var card model.OsuMapCard
	if err := row.Scan(
		&card.ID, 
		&card.Name, 
		&card.MapID, 
		&card.FullCombo, 
		&card.Miss, 
		&card.Description,
		&card.Problems,
		&card.CreatedAt,
		&card.UpdatedAt,
	); err != nil {
		return model.OsuMapCard{}, err
	}

	return card, nil
}