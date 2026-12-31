package mysqlstore

import (
	"context"
	"database/sql"

	"dotopia/api/internal/group"
	"dotopia/api/internal/space"
)

var groupSchema = []string{
	`CREATE TABLE IF NOT EXISTS chat_groups (
 id BIGINT PRIMARY KEY AUTO_INCREMENT, office_id BIGINT NOT NULL,
 name VARCHAR(60) NOT NULL, seq BIGINT NOT NULL DEFAULT 0,
 UNIQUE(id,office_id), FOREIGN KEY(office_id) REFERENCES offices(id) ON DELETE CASCADE
 ) DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS chat_members (
 joined BIGINT PRIMARY KEY AUTO_INCREMENT, group_id BIGINT NOT NULL, office_id BIGINT NOT NULL,
 user_id BIGINT NOT NULL, after_seq BIGINT NOT NULL, read_seq BIGINT NOT NULL,
 UNIQUE(group_id,user_id), INDEX(user_id,group_id),
 FOREIGN KEY(group_id,office_id) REFERENCES chat_groups(id,office_id) ON DELETE CASCADE,
 FOREIGN KEY(office_id,user_id) REFERENCES memberships(office_id,user_id) ON DELETE CASCADE
 )`,
	groupPostSchema,
	groupFileSchema,
}

func (s *Store) CreateGroup(ctx context.Context, actor, office int64, raw string) (int64, error) {
	name, err := space.Name(raw)
	if err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO chat_groups(office_id,name)
 SELECT office_id,? FROM memberships WHERE office_id=? AND user_id=?`, name, office, actor)
	if err = changed(res, err); err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO chat_members(group_id,office_id,user_id,after_seq,read_seq) VALUES(?,?,?,0,0)`, id, office, actor); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

type chatAccess struct {
	office, seq, after, joined int64
	name                       string
	members                    group.Members
}

// Serialize membership changes and posts so the join boundary is unambiguous.
func (s *Store) withGroup(ctx context.Context, actor, id int64, fn func(*sql.Tx, chatAccess) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var a chatAccess
	err = tx.QueryRowContext(ctx, `SELECT g.office_id,g.seq,g.name,m.after_seq,m.joined
 FROM chat_groups g JOIN chat_members m ON g.id=m.group_id
 WHERE g.id=? AND m.user_id=? FOR UPDATE`, id, actor).Scan(&a.office, &a.seq, &a.name, &a.after, &a.joined)
	if err == sql.ErrNoRows {
		return space.ErrDenied
	}
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT m.user_id,COALESCE(p.display_name,'') FROM chat_members m
 LEFT JOIN profiles p ON p.user_id=m.user_id WHERE m.group_id=? ORDER BY m.joined`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var member group.Member
		if err := rows.Scan(&member.ID, &member.Name); err != nil {
			return err
		}
		a.members = append(a.members, member)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := fn(tx, a); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ChangeGroup(ctx context.Context, actor, id, target int64, add bool) ([]int64, error) {
	var peers []int64
	err := s.withGroup(ctx, actor, id, func(tx *sql.Tx, a chatAccess) error {
		if !a.members.CanChange(actor, target, add) {
			return space.ErrDenied
		}
		peers = a.members.IDs()
		if add {
			peers = append(peers, target)
			return changed(tx.ExecContext(ctx, `INSERT INTO chat_members(group_id,office_id,user_id,after_seq,read_seq)
 SELECT ?,office_id,user_id,?,? FROM memberships WHERE office_id=? AND user_id=?`, id, a.seq, a.seq, a.office, target))
		}
		return changed(tx.ExecContext(ctx, "DELETE FROM chat_members WHERE group_id=? AND user_id=?", id, target))
	})
	return peers, err
}
