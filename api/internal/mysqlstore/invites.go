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

func (s *Store) Apply(ctx context.Context, link, guest, raw string) error {
	name, err := space.Name(raw)
	if err != nil {
		return err
	}
	if link == "" || guest == "" {
		return space.ErrDenied
	}
	return changed(s.db.ExecContext(ctx, `UPDATE invitations SET status='pending',guest_hash=?,display_name=?,link_hash=NULL
 WHERE link_hash=? AND status='issued' AND expires_at>UTC_TIMESTAMP(6)`, digest(guest), name, digest(link)))
}

func (s *Store) Pending(ctx context.Context, host int64) ([]space.Request, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT i.id,i.display_name,o.name,COALESCE(f.name,''),COALESCE(r.name,'')
 FROM invitations i JOIN offices o ON i.office_id=o.id
 LEFT JOIN floors f ON i.floor_id=f.id LEFT JOIN rooms r ON i.room_id=r.id
 WHERE i.host=? AND i.status='pending' AND i.expires_at>UTC_TIMESTAMP(6) ORDER BY i.id`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	requests := []space.Request{}
	for rows.Next() {
		var request space.Request
		if err := rows.Scan(&request.ID, &request.Name, &request.Office, &request.Floor, &request.Room); err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, rows.Err()
}

func (s *Store) Decide(ctx context.Context, host, id int64, approve bool) error {
	status := "rejected"
	if approve {
		status = "approved"
	}
	return changed(s.db.ExecContext(ctx, `UPDATE invitations SET status=? WHERE id=? AND host=? AND status='pending' AND expires_at>UTC_TIMESTAMP(6)`, status, id, host))
}

// A nonzero room narrows the query for periodic WebSocket authorization.
func (s *Store) Visit(ctx context.Context, guest string, room int64) (space.Visit, error) {
	v := space.Visit{Rooms: []space.Room{}}
	if guest == "" {
		return v, space.ErrDenied
	}
	rows, err := s.db.QueryContext(ctx, `SELECT i.status,i.display_name,r.id,CONCAT(o.name,' / ',f.name,' / ',r.name)
 FROM invitations i
 JOIN offices o ON o.id=i.office_id
 LEFT JOIN floors f ON i.status='approved' AND f.office_id=i.office_id AND (i.floor_id IS NULL OR i.floor_id=f.id)
 LEFT JOIN rooms r ON r.floor_id=f.id AND (i.room_id IS NULL OR i.room_id=r.id)
 WHERE i.guest_hash=? AND i.expires_at>UTC_TIMESTAMP(6) AND (?=0 OR r.id=?)
 ORDER BY f.id,r.id`, digest(guest), room, room)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var id sql.NullInt64
		var path sql.NullString
		if err := rows.Scan(&v.Status, &v.DisplayName, &id, &path); err != nil {
			return v, err
		}
		if id.Valid {
			v.Rooms = append(v.Rooms, space.Room{ID: id.Int64, Name: path.String})
		}
	}
	if err := rows.Err(); err != nil {
		return v, err
	}
	if v.Status == "" {
		return v, space.ErrDenied
	}
	return v, nil
}
