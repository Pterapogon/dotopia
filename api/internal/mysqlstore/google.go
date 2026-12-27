package mysqlstore

import (
	"context"
	"database/sql"
	"errors"

	"dotopia/api/internal/account"
)

// Google identifies an account by subject. A matching email is never a
// substitute for an explicit link to a password account.
func (s *Store) Google(ctx context.Context, sub, email string) (account.User, error) {
	var u account.User
	err := s.db.QueryRowContext(ctx, `SELECT u.id,u.email FROM google_identities g
 JOIN users u ON g.user_id=u.id WHERE g.subject=?`, sub).Scan(&u.ID, &u.Email)
	if !errors.Is(err, sql.ErrNoRows) {
		return u, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return u, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "INSERT INTO users(email) VALUES (?)", email)
	if err != nil {
		return u, conflict(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return u, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO google_identities(subject,user_id) VALUES (?,?)", sub, id); err != nil {
		return u, conflict(err)
	}
	return account.User{ID: id, Email: email}, tx.Commit()
}
