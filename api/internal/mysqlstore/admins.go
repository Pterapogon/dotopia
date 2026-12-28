package mysqlstore

import (
	"context"
	"database/sql"
	"errors"

	"dotopia/api/internal/space"
	"github.com/go-sql-driver/mysql"
)

func (s *Store) Admins(ctx context.Context, actor, office int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT me.role, a.user_id FROM memberships me
 LEFT JOIN memberships a ON me.office_id=a.office_id AND a.role='admin'
 WHERE me.user_id=? AND me.office_id=? AND me.role='owner' ORDER BY a.user_id`, actor, office)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	var role space.Role
	for rows.Next() {
		var id sql.NullInt64
		if err := rows.Scan(&role, &id); err != nil {
			return nil, err
		}
		if id.Valid {
			ids = append(ids, id.Int64)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !role.CanManageAdmins() {
		return nil, space.ErrDenied
	}
	return ids, nil
}

func (s *Store) SetAdmin(ctx context.Context, actor, office, target int64, add bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var role space.Role
	err = tx.QueryRowContext(ctx, "SELECT role FROM memberships WHERE user_id=? AND office_id=? FOR UPDATE", actor, office).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return space.ErrDenied
	}
	if err != nil {
		return err
	}
	if !role.CanManageAdmins() || target == actor {
		return space.ErrDenied
	}
	if add {
		res, err := tx.ExecContext(ctx, `INSERT INTO memberships(office_id,user_id,role)
 SELECT ?,id,'admin' FROM users WHERE id=?`, office, target)
		if err != nil {
			var dbErr *mysql.MySQLError
			if errors.As(err, &dbErr) && dbErr.Number == 1062 {
				return space.ErrConflict
			}
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return space.ErrDenied
		}
	} else {
		if _, err := tx.ExecContext(ctx, "DELETE FROM memberships WHERE office_id=? AND user_id=? AND role='admin'", office, target); err != nil {
			return err
		}
	}
	return tx.Commit()
}
