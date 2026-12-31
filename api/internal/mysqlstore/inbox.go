package mysqlstore

import (
	"context"
	"database/sql"

	"dotopia/api/internal/dm"
)

func (s *Store) Inbox(ctx context.Context, self int64) ([]dm.Thread, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT d.office_id,d.peer,COALESCE(pr.display_name,''),d.unread
 FROM (
 SELECT office_id,IF(sender=?,recipient,sender) peer,
 SUM(recipient=? AND is_read=FALSE) unread,MAX(id) latest
 FROM direct_messages WHERE sender=? OR recipient=?
 GROUP BY office_id,peer
 ) d
 JOIN memberships me ON me.office_id=d.office_id AND me.user_id=?
 JOIN memberships partner ON partner.office_id=d.office_id AND partner.user_id=d.peer
 LEFT JOIN profiles pr ON pr.user_id=d.peer ORDER BY d.latest DESC`, self, self, self, self, self)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []dm.Thread{}
	for rows.Next() {
		var t dm.Thread
		if err := rows.Scan(&t.Office, &t.Peer, &t.Name, &t.Unread); err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

// Never mark a message delivered after the last displayed ID as read.
func (s *Store) ReadDM(ctx context.Context, p dm.Pair, through int64) (bool, error) {
	var updated bool
	err := s.withPair(ctx, p, func(tx *sql.Tx, _ string) error {
		result, err := tx.ExecContext(ctx, `UPDATE direct_messages SET is_read=TRUE
 WHERE office_id=? AND recipient=? AND sender=? AND id<=? AND is_read=FALSE`, p.Office, p.Self, p.Peer, through)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		updated = n > 0
		return err
	})
	return updated, err
}
