package pgstorage

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) CreateLink(ctx context.Context, linkInfo *models.LinkInfo) error {
	tx, err := storage.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "begin transaction")
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(linkInfo.UserID))
	if err != nil {
		return errors.Wrap(err, "lock user")
	}

	queryText, args, err := storage.getUserPlanQuery(linkInfo.UserID).ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	var plan models.Plan
	err = tx.QueryRow(ctx, queryText, args...).Scan(&plan.ID, &plan.Name, &plan.LinkLimit)
	if err != nil {
		return errors.Wrap(err, "query error")
	}

	queryText, args, err = storage.countUserLinksQuery(linkInfo.UserID).ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	var count int64
	err = tx.QueryRow(ctx, queryText, args...).Scan(&count)
	if err != nil {
		return errors.Wrap(err, "query error")
	}

	if count >= int64(plan.LinkLimit) {
		return errors.New("Превышен лимит ссылок")
	}

	query := storage.insertQuery(linkInfo)
	queryText, args, err = query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	err = tx.QueryRow(ctx, queryText, args...).Scan(&linkInfo.ID)
	if err != nil {
		return errors.Wrap(err, "exec query")
	}

	return tx.Commit(ctx)
}

func (storage *PGstorage) insertQuery(linkInfo *models.LinkInfo) squirrel.Sqlizer {
	q := squirrel.Insert(tableName).Columns(UserIDColumnName, OriginalURLColumnName, ShortCodeColumnName, IsActiveColumnName).
		Values(linkInfo.UserID, linkInfo.OriginalURL, linkInfo.ShortCode, linkInfo.IsActive).
		PlaceholderFormat(squirrel.Dollar).Suffix("RETURNING " + IDColumnName)
	return q
}

func (storage *PGstorage) UpsertSubscription(ctx context.Context, subscription *models.Subscription) error {
	tx, err := storage.db.Begin(ctx)
	if err != nil {
		return errors.Wrap(err, "begin transaction")
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(subscription.UserID))
	if err != nil {
		return errors.Wrap(err, "lock user")
	}

	query := storage.upsertSubscriptionQuery(subscription)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	_, err = tx.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "exec query")
	}

	return tx.Commit(ctx)
}

func (storage *PGstorage) upsertSubscriptionQuery(subscription *models.Subscription) squirrel.Sqlizer {
	q := squirrel.Insert(subscriptionsTableName).Columns(UserIDColumnName, PlanIDColumnName).
		Values(subscription.UserID, subscription.PlanID).
		PlaceholderFormat(squirrel.Dollar).
		Suffix("ON CONFLICT (" + UserIDColumnName + ") DO UPDATE SET " + PlanIDColumnName + " = EXCLUDED." + PlanIDColumnName)
	return q
}
