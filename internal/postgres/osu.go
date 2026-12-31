package postgres

import (
	"context"
	"fmt"
	"uuid"
	"github.com/LeezyWannaFall/WorstProgress/internal/model"
)

// 1. NewCard
func (s *Store) NewOsuMapCard(ctx context.Context, name, desc, problems string, mapID, miss int, fc bool) error {
	query := `
		INSERT INTO osumap_cards
		VALUES($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.Exec(ctx, query, name, mapID, fc, miss, desc, problems)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	return nil
}

// 2. UpdateCard
func (s *Store) UpdateOsuMapCard(ctx context.Context, args ...any) error {
	// To do: implement method
}

// 3. DeleteCard
func (s *Store) DeleteOsuMapCard(ctx context.Context, id uuid.UUID) error {
	// To do: implement method
}

// 4. ListOfCards
func (s *Store) ListOfCards(ctx context.Context) ([]model.OsuMapCard, error) {
	// To do: implement method
}

// 5. GetCard
func (s *Store) GetOsuMapCard(ctx context.Context, args ...any) (model.OsuMapCard, error) {
	// To do: implement method
}