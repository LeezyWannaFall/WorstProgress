package service

import (
	"context"
	"uuid"
	"github.com/LeezyWannaFall/WorstProgress/internal/model"
)

type OsuRepository interface {
	NewOsuMapCard(ctx context.Context, name, desc, problems string, mapID, miss int, fc bool) error 
	UpdateOsuMapCard(ctx context.Context, id uuid.UUID, newCard model.OsuMapCard) error
	DeleteOsuMapCard(ctx context.Context, id uuid.UUID) error
	ListOfCards(ctx context.Context) ([]model.OsuMapCard, error)
	GetOsuMapCard(ctx context.Context, id uuid.UUID) (model.OsuMapCard, error)
}

type LeetcodeRepository interface {
	NewLeetCodeCard(ctx context.Context, name, desc, problems string, number int, complete bool) error
	UpdateLeetCodeCard(ctx context.Context, id uuid.UUID, newCard model.LeetCodeCard) error
	DeleteLeetCodeCard(ctx context.Context, id uuid.UUID) error
	ListLeetCodeCards(ctx context.Context) ([]model.LeetCodeCard, error)
	GetLeetCodeCard(ctx context.Context, id uuid.UUID) (model.LeetCodeCard, error)
}