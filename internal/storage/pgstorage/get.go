package pgstorage

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) GetLinkByShortCode(ctx context.Context, shortCode string) (*models.LinkInfo, error) {
	query := storage.getQuery(shortCode)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}

	var link models.LinkInfo

	err = storage.db.QueryRow(ctx, queryText, args...).Scan(&link.ID, &link.UserID, &link.OriginalURL, &link.ShortCode, &link.IsActive, &link.ClickCount, &link.LastClickedAt)
	if err != nil {
		return nil, errors.Wrap(err, "query error")
	}

	return &link, nil
}

func (storage *PGstorage) getQuery(shortCode string) squirrel.Sqlizer {
	q := squirrel.Select(IDColumnName, UserIDColumnName, OriginalURLColumnName, ShortCodeColumnName, IsActiveColumnName, ClickCountColumnName, LastClickedAtColumnName).From(tableName).
		Where(squirrel.Eq{ShortCodeColumnName: shortCode}).PlaceholderFormat(squirrel.Dollar)
	return q
}

func (storage *PGstorage) GetUserPlan(ctx context.Context, userID uint64) (*models.Plan, error) {
	query := storage.getUserPlanQuery(userID)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}

	var plan models.Plan
	err = storage.db.QueryRow(ctx, queryText, args...).Scan(&plan.ID, &plan.Name, &plan.LinkLimit)
	if err != nil {
		return nil, errors.Wrap(err, "query error")
	}

	return &plan, nil
}

func (storage *PGstorage) getUserPlanQuery(userID uint64) squirrel.Sqlizer {
	q := squirrel.Select("p.id", "p.name", "p.link_limit").From(plansTableName+" p").
		LeftJoin(subscriptionsTableName+" s ON s.plan_id = p.id AND s.user_id = ?", userID).
		Where("s.user_id IS NOT NULL OR p.name = ?", "free").
		OrderBy("s.user_id IS NOT NULL DESC").Limit(1).PlaceholderFormat(squirrel.Dollar)
	return q
}

func (storage *PGstorage) CountUserLinks(ctx context.Context, userID uint64) (int64, error) {
	query := storage.countUserLinksQuery(userID)
	queryText, args, err := query.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "generate query error")
	}

	var count int64
	err = storage.db.QueryRow(ctx, queryText, args...).Scan(&count)
	if err != nil {
		return 0, errors.Wrap(err, "query error")
	}

	return count, nil
}

func (storage *PGstorage) countUserLinksQuery(userID uint64) squirrel.Sqlizer {
	q := squirrel.Select("COUNT(*)").From(tableName).
		Where(squirrel.Eq{UserIDColumnName: userID, IsActiveColumnName: true}).PlaceholderFormat(squirrel.Dollar)
	return q
}
