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

func (s *Store) NewLeetCodeCard(ctx context.Context, name, desc, problems string, number int, complete bool) error {
	query := `
		INSERT INTO leetcode_cards (id, name, number, complete, description, problems)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	id := pgtype.UUID{Bytes: uuid.New(), Valid: true}
	_, err := s.db.Exec(ctx, query, id, name, number, complete, desc, problems)
	if err != nil {
		return fmt.Errorf("insert leetcode card: %w", err)
	}

	return nil
}

func (s *Store) UpdateLeetCodeCard(ctx context.Context, id uuid.UUID, newCard model.LeetCodeCard) error {
	query := `
		UPDATE leetcode_cards
		SET name = $2,
			number = $3,
			complete = $4,
			description = $5,
			problems = $6,
			updated_at = NOW()
		WHERE id = $1
	`

	tag, err := s.db.Exec(
		ctx, query, pgtype.UUID{Bytes: id, Valid: true},
		newCard.Name, newCard.Number, newCard.Complete, newCard.Description, newCard.Problems,
	)
	if err != nil {
		return fmt.Errorf("update leetcode card: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCardNotFound
	}

	return nil
}

func (s *Store) DeleteLeetCodeCard(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM leetcode_cards
		WHERE id = $1
	`

	tag, err := s.db.Exec(ctx, query, pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		return fmt.Errorf("delete leetcode card: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrCardNotFound
	}

	return nil
}

func (s *Store) ListLeetCodeCards(ctx context.Context) ([]model.LeetCodeCard, error) {
	query := `
		SELECT id, name, number, complete, description, problems, created_at, updated_at
		FROM leetcode_cards
	`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list leetcode cards: %w", err)
	}
	defer rows.Close()

	var cards []model.LeetCodeCard
	for rows.Next() {
		card, err := scanLeetCodeCard(rows)
		if err != nil {
			return nil, fmt.Errorf("scan leetcode card: %w", err)
		}
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate over leetcode cards: %w", err)
	}

	return cards, nil
}

func (s *Store) GetLeetCodeCard(ctx context.Context, id uuid.UUID) (model.LeetCodeCard, error) {
	query := `
		SELECT id, name, number, complete, description, problems, created_at, updated_at
		FROM leetcode_cards
		WHERE id = $1
	`

	card, err := scanLeetCodeCard(s.db.QueryRow(ctx, query, pgtype.UUID{Bytes: id, Valid: true}))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.LeetCodeCard{}, ErrCardNotFound
	}
	if err != nil {
		return model.LeetCodeCard{}, fmt.Errorf("get leetcode card: %w", err)
	}

	return card, nil
}

func scanLeetCodeCard(row pgx.Row) (model.LeetCodeCard, error) {
	var card model.LeetCodeCard
	if err := row.Scan(
		&card.ID,
		&card.Name,
		&card.Number,
		&card.Complete,
		&card.Description,
		&card.Problems,
		&card.CreatedAt,
		&card.UpdatedAt,
	); err != nil {
		return model.LeetCodeCard{}, err
	}

	return card, nil
}
