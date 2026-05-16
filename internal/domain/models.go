package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleViewer  Role = "viewer"
)

func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleManager, RoleViewer:
		return true
	}
	return false
}

type User struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Role      Role      `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Item struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Quantity    int       `json:"quantity"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ItemInput struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
}

type HistoryAction string

const (
	ActionInsert HistoryAction = "INSERT"
	ActionUpdate HistoryAction = "UPDATE"
	ActionDelete HistoryAction = "DELETE"
)

type HistoryEntry struct {
	ID        int64          `json:"id"`
	ItemID    uuid.UUID      `json:"item_id"`
	Action    HistoryAction  `json:"action"`
	ActorID   *uuid.UUID     `json:"actor_id,omitempty"`
	ActorName *string        `json:"actor_name,omitempty"`
	Changes   map[string]any `json:"changes"`
	CreatedAt time.Time      `json:"created_at"`
}

type HistoryFilter struct {
	ItemID  *uuid.UUID
	ActorID *uuid.UUID
	Action  *HistoryAction
	From    *time.Time
	To      *time.Time
	Limit   int
	Offset  int
}
