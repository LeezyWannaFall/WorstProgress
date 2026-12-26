package model

import (
	"time"
	"uuid"
)

type LeetCodeCard struct {
	ID          uuid.UUID
	Name        string
	Number      int
	Complete    bool
	Description string
	Problems    string
	CreatedAt	time.Time
	UpdatedAt	time.Time
}

type OsuMapCard struct {
	ID          uuid.UUID
	Name        string
	MapID		int
	FullCombo   bool
	Miss 		int
	Description string
	Problems    string
	CreatedAt	time.Time
	UpdatedAt	time.Time
}

