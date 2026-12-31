package mysqlstore

import (
	"context"
	"database/sql"
	"dotopia/api/internal/group"
	"dotopia/api/internal/space"
)

const groupFileSchema = `CREATE TABLE IF NOT EXISTS group_files (
 group_id BIGINT NOT NULL, seq BIGINT NOT NULL, content MEDIUMBLOB NOT NULL,
 PRIMARY KEY(group_id,seq),
 FOREIGN KEY(group_id,seq) REFERENCES group_posts(group_id,seq) ON DELETE CASCADE
 )`

func (s *Store) ShareFile(ctx context.Context, actor, id int64, name string, data []byte) ([]int64, error) {
	if !group.ValidFile(name, len(data)) {
		return nil, group.ErrFile
	}
	return s.appendPost(ctx, actor, id, name, data)
}

func (s *Store) GroupFile(ctx context.Context, actor, id, seq int64) (string, []byte, error) {
	var name string
	var data []byte
	err := s.db.QueryRowContext(ctx, `SELECT p.body,f.content FROM group_files f
 JOIN group_posts p USING(group_id,seq)
 JOIN chat_members m ON m.group_id=f.group_id
 WHERE m.user_id=? AND f.group_id=? AND f.seq=? AND f.seq>m.after_seq`, actor, id, seq).Scan(&name, &data)
	if err == sql.ErrNoRows {
		err = space.ErrDenied
	}
	return name, data, err
}

// RemoveFile preserves the post sequence and read cursors, but drops the name and bytes.
func (s *Store) RemoveFile(ctx context.Context, actor, id, seq int64) ([]int64, error) {
	var peers []int64
	err := s.withGroup(ctx, actor, id, func(tx *sql.Tx, a chatAccess) error {
		if seq <= a.after {
			return space.ErrDenied
		}
		result, err := tx.ExecContext(ctx, `DELETE f FROM group_files f
 JOIN group_posts p USING(group_id,seq)
 WHERE f.group_id=? AND f.seq=? AND p.sender=?`, id, seq, actor)
		if err = changed(result, err); err != nil {
			return err
		}
		peers = a.members.IDs()
		_, err = tx.ExecContext(ctx, "UPDATE group_posts SET body='' WHERE group_id=? AND seq=?", id, seq)
		return err
	})
	return peers, err
}
