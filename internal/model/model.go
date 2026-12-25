package model

import (
	"uuid"
)

type LeetCodeCard struct {
	ID          uuid.UUID
	Name        string
	Number      int
	Complete    bool
	Description string
	Problems    string
}

type OsuMapCard struct {
	ID          uuid.UUID
	Name        string
	FullCombo   bool
	Description string
	Problems    string
}
