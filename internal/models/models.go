package models

import (
	"time"
)

type LinkInfo struct {
	ID            uint64
	UserID        uint64
	OriginalURL   string
	ShortCode     string
	IsActive      bool
	ClickCount    uint64
	LastClickedAt *time.Time
}

type Plan struct {
	ID        uint64
	Name      string
	LinkLimit int
}

type Subscription struct {
	UserID uint64
	PlanID uint64
}

type ClickEvent struct {
	LinkID    uint64
	ClickedAt time.Time
}

type LinkEvent struct {
	ShortCode string
}
