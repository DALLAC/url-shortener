package pgstorage

import "time"

type LinkInfo struct {
	ID            uint64     `db:"id"`
	UserID        uint64     `db:"user_id"`
	OriginalURL   string     `db:"original_url"`
	ShortCode     string     `db:"short_code"`
	IsActive      bool       `db:"is_active"`
	ClickCount    uint64     `db:"click_count"`
	LastClickedAt *time.Time `db:"last_clicked_at"`
}

type Plan struct {
	ID        uint64 `db:"id"`
	Name      string `db:"name"`
	LinkLimit int    `db:"link_limit"`
}

type Subscription struct {
	UserID uint64 `db:"user_id"`
	PlanID uint64 `db:"plan_id"`
}

const (
	tableName              = "links"
	plansTableName         = "plans"
	subscriptionsTableName = "subscriptions"

	IDColumnName            = "id"
	UserIDColumnName        = "user_id"
	NameColumnName          = "name"
	LinkLimitColumnName     = "link_limit"
	PlanIDColumnName        = "plan_id"
	OriginalURLColumnName   = "original_url"
	ShortCodeColumnName     = "short_code"
	IsActiveColumnName      = "is_active"
	ClickCountColumnName    = "click_count"
	LastClickedAtColumnName = "last_clicked_at"
)
