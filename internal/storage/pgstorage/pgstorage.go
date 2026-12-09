package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorge(connString string) (*PGstorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &PGstorage{
		db: db,
	}
	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) initTables() error {
	sql := fmt.Sprintf(`
    CREATE TABLE IF NOT EXISTS %v (
        %v SERIAL PRIMARY KEY,
        %v INT NOT NULL,
        %v TEXT NOT NULL,
        %v VARCHAR(6) UNIQUE NOT NULL,
		%v BOOLEAN NOT NULL DEFAULT TRUE,
		%v INT NOT NULL DEFAULT 0,
		%v TIMESTAMPTZ
    )`, tableName, IDColumnName, UserIDColumnName, OriginalURLColumnName,
		ShortCodeColumnName, IsActiveColumnName, ClickCountColumnName, LastClickedAtColumnName)
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initition tables")
	}

	sql = fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %v (
			%v SERIAL PRIMARY KEY,
			%v VARCHAR(50) UNIQUE NOT NULL,
			%v INT NOT NULL
		)
	`, plansTableName, IDColumnName, NameColumnName, LinkLimitColumnName)
	_, err = s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initialize plans table")
	}

	sql = fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %v (
			%v INT PRIMARY KEY,
			%v INT NOT NULL REFERENCES %v(%v)
		)
	`, subscriptionsTableName, UserIDColumnName, PlanIDColumnName, plansTableName, IDColumnName)
	_, err = s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "initialize subscriptions table")
	}

	query := squirrel.Insert(plansTableName).
		Columns(NameColumnName, LinkLimitColumnName).
		Values("free", 2).
		Values("premium", 5).
		PlaceholderFormat(squirrel.Dollar).
		Suffix("ON CONFLICT DO NOTHING")
	queryText, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "generate plans insert query")
	}

	_, err = s.db.Exec(context.Background(), queryText, args...)
	if err != nil {
		return errors.Wrap(err, "insert default plans")
	}

	return nil
}
