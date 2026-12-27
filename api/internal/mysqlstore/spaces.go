package mysqlstore

import (
	"context"
	"database/sql"
	"errors"

	"dotopia/api/internal/space"
)

var spaceSchema = []string{
	`CREATE TABLE IF NOT EXISTS offices (
 id BIGINT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(60) NOT NULL
 ) DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS memberships (
 office_id BIGINT NOT NULL, user_id BIGINT NOT NULL,
 role ENUM('owner','admin') NOT NULL,
 PRIMARY KEY(office_id,user_id), INDEX(user_id),
 FOREIGN KEY(office_id) REFERENCES offices(id) ON DELETE CASCADE,
 FOREIGN KEY(user_id) REFERENCES users(id)
 )`,
	`CREATE TABLE IF NOT EXISTS floors (
 id BIGINT AUTO_INCREMENT PRIMARY KEY, office_id BIGINT NOT NULL, name VARCHAR(60) NOT NULL,
 FOREIGN KEY(office_id) REFERENCES offices(id) ON DELETE CASCADE
 ) DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS rooms (
 id BIGINT AUTO_INCREMENT PRIMARY KEY, floor_id BIGINT NOT NULL, name VARCHAR(60) NOT NULL,
 FOREIGN KEY(floor_id) REFERENCES floors(id) ON DELETE CASCADE
 ) DEFAULT CHARSET=utf8mb4`,
}

func (s *Store) Offices(ctx context.Context, user int64) ([]space.Office, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT o.id,o.name,m.role,f.id,f.name,r.id,r.name
 FROM memberships m JOIN offices o ON m.office_id=o.id
 JOIN floors f ON f.office_id=o.id JOIN rooms r ON r.floor_id=f.id
 WHERE m.user_id=? ORDER BY o.id,f.id,r.id`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []space.Office{}
	for rows.Next() {
		var o space.Office
		var f space.Floor
		var r space.Room
		if err := rows.Scan(&o.ID, &o.Name, &o.Role, &f.ID, &f.Name, &r.ID, &r.Name); err != nil {
			return nil, err
		}
		if len(result) == 0 || result[len(result)-1].ID != o.ID {
			result = append(result, o)
		}
		last := &result[len(result)-1]
		if len(last.Floors) == 0 || last.Floors[len(last.Floors)-1].ID != f.ID {
			last.Floors = append(last.Floors, f)
		}
		floor := &last.Floors[len(last.Floors)-1]
		floor.Rooms = append(floor.Rooms, r)
	}
	return result, rows.Err()
}

func (s *Store) CanEnter(ctx context.Context, user, room int64) error {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM rooms r JOIN floors f ON r.floor_id=f.id
 JOIN memberships m ON m.office_id=f.office_id WHERE r.id=? AND m.user_id=?`, room, user).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return space.ErrDenied
	}
	return err
}

// Create inserts an office (no parent), floor (office parent), or room
// (floor parent). Every new office and floor starts with a usable room.
func (s *Store) CreateSpace(ctx context.Context, user, office, floor int64, raw string) (int64, error) {
	name, err := space.Name(raw)
	if err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var created int64
	if office == 0 {
		if floor != 0 {
			return 0, space.ErrDenied
		}
		res, err := tx.ExecContext(ctx, "INSERT INTO offices(name) VALUES (?)", name)
		if err != nil {
			return 0, err
		}
		office, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO memberships VALUES (?,?,?)", office, user, space.Owner); err != nil {
			return 0, err
		}
		created = office
		name = "1F"
	} else {
		var role space.Role
		err := tx.QueryRowContext(ctx, "SELECT role FROM memberships WHERE user_id=? AND office_id=? FOR SHARE", user, office).Scan(&role)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, space.ErrDenied
		}
		if err != nil {
			return 0, err
		}
		if !role.CanEdit() {
			return 0, space.ErrDenied
		}
	}
	if floor == 0 {
		res, err := tx.ExecContext(ctx, "INSERT INTO floors(office_id,name) VALUES (?,?)", office, name)
		if err != nil {
			return 0, err
		}
		floor, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
		if created == 0 {
			created = floor
		}
		name = "メインルーム"
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO rooms(floor_id,name)
 SELECT id,? FROM floors WHERE id=? AND office_id=?`, name, floor, office)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n != 1 {
		return 0, space.ErrDenied
	}
	if created == 0 {
		created, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	}
	return created, tx.Commit()
}
