package mysqlstore

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"dotopia/api/internal/space"
)

const inviteSchema = `CREATE TABLE IF NOT EXISTS invitations (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 office_id BIGINT NOT NULL, host BIGINT NOT NULL, floor_id BIGINT, room_id BIGINT,
 link_hash BINARY(32) UNIQUE, guest_hash BINARY(32) UNIQUE,
 display_name VARCHAR(60), status ENUM('issued','pending','approved','rejected') NOT NULL DEFAULT 'issued',
 expires_at DATETIME(6) NOT NULL, INDEX(expires_at),
 FOREIGN KEY (office_id,host) REFERENCES memberships(office_id,user_id) ON DELETE CASCADE,
 FOREIGN KEY (floor_id) REFERENCES floors(id) ON DELETE CASCADE,
 FOREIGN KEY (room_id) REFERENCES rooms(id) ON DELETE CASCADE
) DEFAULT CHARSET=utf8mb4`

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return space.ErrDenied
	}
	return nil
}

func digest(value string) []byte {
	hash := sha256.Sum256([]byte(value))
	return hash[:]
}

func (s *Store) Invite(ctx context.Context, host int64, scope space.Scope, link string) error {
	if !scope.Valid() || link == "" {
		return space.ErrDenied
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var role space.Role
	err = tx.QueryRowContext(ctx, `SELECT role FROM memberships WHERE office_id=? AND user_id=? FOR SHARE`, scope.Office, host).Scan(&role)
	if err == sql.ErrNoRows {
		return space.ErrDenied
	}
	if err != nil {
		return err
	}
	if !role.CanInvite() {
		return space.ErrDenied
	}
	err = changed(tx.ExecContext(ctx, `INSERT INTO invitations(office_id,host,floor_id,room_id,link_hash,expires_at)
 SELECT ?,?,NULLIF(?,0),NULLIF(?,0),?,TIMESTAMPADD(SECOND,?,UTC_TIMESTAMP(6))
 FROM floors f JOIN rooms r ON r.floor_id=f.id
 WHERE f.office_id=? AND (?=0 OR f.id=?) AND (?=0 OR r.id=?) LIMIT 1`,
		scope.Office, host, scope.Floor, scope.Room, digest(link), int(space.InviteLifetime.Seconds()),
		scope.Office, scope.Floor, scope.Floor, scope.Room, scope.Room))
	if err != nil {
		return err
	}
	return tx.Commit()
}
