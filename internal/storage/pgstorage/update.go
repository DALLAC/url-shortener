package pgstorage

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

func (storage *PGstorage) UpdateClickStats(ctx context.Context, event *models.ClickEvent) error {
	query := storage.updateQuery(event)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate update query error")
	}

	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "exec query")
	}

	return nil
}

func (storage *PGstorage) updateQuery(event *models.ClickEvent) squirrel.Sqlizer {
	q := squirrel.Update(tableName).Set(ClickCountColumnName, squirrel.Expr(ClickCountColumnName+" + 1")).
		Set(LastClickedAtColumnName, squirrel.Expr("GREATEST("+LastClickedAtColumnName+", ?)", event.ClickedAt)).
		Where(squirrel.Eq{IDColumnName: event.LinkID}).PlaceholderFormat(squirrel.Dollar)
	return q
}

func (storage *PGstorage) UpdateLink(ctx context.Context, linkInfo *models.LinkInfo) error {
	query := storage.updateLinkQuery(linkInfo)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	result, err := storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "exec query")
	}
	if result.RowsAffected() == 0 {
		return errors.New("Ссылка не найдена")
	}

	return nil
}

func (storage *PGstorage) updateLinkQuery(linkInfo *models.LinkInfo) squirrel.Sqlizer {
	q := squirrel.Update(tableName).Set(OriginalURLColumnName, linkInfo.OriginalURL).
		Where(squirrel.Eq{UserIDColumnName: linkInfo.UserID, ShortCodeColumnName: linkInfo.ShortCode}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}

func (storage *PGstorage) DisableLink(ctx context.Context, linkInfo *models.LinkInfo) error {
	query := storage.disableLinkQuery(linkInfo)
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate query error")
	}

	result, err := storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		return errors.Wrap(err, "exec query")
	}
	if result.RowsAffected() == 0 {
		return errors.New("Ссылка не найдена")
	}

	return nil
}

func (storage *PGstorage) disableLinkQuery(linkInfo *models.LinkInfo) squirrel.Sqlizer {
	q := squirrel.Update(tableName).Set(IsActiveColumnName, false).
		Where(squirrel.Eq{UserIDColumnName: linkInfo.UserID, ShortCodeColumnName: linkInfo.ShortCode}).
		PlaceholderFormat(squirrel.Dollar)
	return q
}
