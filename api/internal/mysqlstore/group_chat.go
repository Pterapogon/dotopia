package mysqlstore

import (
	"context"
	"database/sql"
	"slices"

	"dotopia/api/internal/dm"
	"dotopia/api/internal/group"
	"dotopia/api/internal/space"
)

const groupPostSchema = `CREATE TABLE IF NOT EXISTS group_posts (
 group_id BIGINT NOT NULL, seq BIGINT NOT NULL, sender BIGINT NOT NULL,
 body VARCHAR(500) NOT NULL, sent BIGINT NOT NULL,
 PRIMARY KEY(group_id,seq),
 FOREIGN KEY(group_id) REFERENCES chat_groups(id) ON DELETE CASCADE,
 FOREIGN KEY(sender) REFERENCES users(id)
 ) DEFAULT CHARSET=utf8mb4`

func (s *Store) GroupInbox(ctx context.Context, actor int64) ([]group.Thread, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT g.id,g.office_id,g.name,m.joined,
 (SELECT COUNT(*) FROM group_posts p WHERE p.group_id=g.id AND p.seq>m.read_seq AND p.sender<>m.user_id) unread
 FROM chat_members m JOIN chat_groups g ON m.group_id=g.id WHERE m.user_id=? ORDER BY unread DESC,g.id DESC`, actor)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []group.Thread{}
	for rows.Next() {
		var t group.Thread
		if err := rows.Scan(&t.ID, &t.Office, &t.Name, &t.Joined, &t.Unread); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func (s *Store) PostGroup(ctx context.Context, actor, id int64, raw string) ([]int64, error) {
	text, err := dm.Body(raw)
	if err != nil {
		return nil, err
	}
	return s.appendPost(ctx, actor, id, text, nil)
}

func (s *Store) appendPost(ctx context.Context, actor, id int64, text string, data []byte) ([]int64, error) {
	var peers []int64
	err := s.withGroup(ctx, actor, id, func(tx *sql.Tx, a chatAccess) error {
		peers = a.members.IDs()
		if _, err := tx.ExecContext(ctx, "UPDATE chat_groups SET seq=seq+1 WHERE id=?", id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO group_posts(group_id,seq,sender,body,sent)
 VALUES(?,?,?,?,UNIX_TIMESTAMP(CURRENT_TIMESTAMP(3))*1000)`, id, a.seq+1, actor, text)
		if err == nil && data != nil {
			_, err = tx.ExecContext(ctx, "INSERT INTO group_files(group_id,seq,content) VALUES(?,?,?)", id, a.seq+1, data)
		}
		return err
	})
	return peers, err
}

func (s *Store) GroupHistory(ctx context.Context, actor, id, before int64) (group.History, error) {
	var page group.History
	err := s.withGroup(ctx, actor, id, func(tx *sql.Tx, a chatAccess) error {
		page.Members = a.members
		page.Joined = a.joined
		page.Name = a.name
		page.Messages = []dm.Message{}
		rows, err := tx.QueryContext(ctx, `SELECT seq,sender,body,sent,COALESCE(OCTET_LENGTH(content),0)
 FROM group_posts LEFT JOIN group_files USING(group_id,seq)
 WHERE group_id=? AND seq>? AND (?=0 OR seq<?) ORDER BY seq DESC LIMIT ?`, id, a.after, before, before, dm.PageSize+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if len(page.Messages) == dm.PageSize {
				page.More = true
				break
			}
			var m dm.Message
			if err := rows.Scan(&m.ID, &m.Sender, &m.Body, &m.Sent, &m.FileBytes); err != nil {
				return err
			}
			m.FileRemoved = m.Body == ""
			page.Messages = append(page.Messages, m)
		}
		slices.Reverse(page.Messages)
		return rows.Err()
	})
	return page, err
}

func (s *Store) ReadGroup(ctx context.Context, actor, id, through int64) (bool, error) {
	var updated bool
	err := s.withGroup(ctx, actor, id, func(tx *sql.Tx, a chatAccess) error {
		if through <= a.after || through > a.seq {
			return space.ErrDenied
		}
		res, err := tx.ExecContext(ctx, `UPDATE chat_members SET read_seq=? WHERE joined=? AND read_seq<?`, through, a.joined, through)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		updated = n > 0
		return err
	})
	return updated, err
}
