package mysqlstore

import (
	"context"
	"database/sql"
	"slices"

	"dotopia/api/internal/dm"
	"dotopia/api/internal/space"
)

const dmSchema = `CREATE TABLE IF NOT EXISTS direct_messages (
 id BIGINT PRIMARY KEY AUTO_INCREMENT,
 office_id BIGINT NOT NULL, sender BIGINT NOT NULL, recipient BIGINT NOT NULL,
 body VARCHAR(500) NOT NULL, sent BIGINT NOT NULL,
 is_read BOOLEAN NOT NULL DEFAULT FALSE,
 INDEX(sender,office_id,recipient,id), INDEX(recipient,office_id,sender,id),
 FOREIGN KEY(office_id) REFERENCES offices(id) ON DELETE CASCADE,
 FOREIGN KEY(sender) REFERENCES users(id), FOREIGN KEY(recipient) REFERENCES users(id),
 CHECK (sender<>recipient)
) DEFAULT CHARSET=utf8mb4`

// Hold both membership rows through each read or write, including read receipts.
func (s *Store) withPair(ctx context.Context, p dm.Pair, fn func(*sql.Tx, string) error) error {
	if !p.Valid() {
		return space.ErrDenied
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var name string
	err = tx.QueryRowContext(ctx, `SELECT COALESCE(pr.display_name,'')
 FROM memberships me JOIN memberships peer ON peer.office_id=me.office_id
 LEFT JOIN profiles pr ON pr.user_id=peer.user_id
 WHERE me.office_id=? AND me.user_id=? AND peer.user_id=? FOR SHARE`, p.Office, p.Self, p.Peer).Scan(&name)
	if err == sql.ErrNoRows {
		return space.ErrDenied
	}
	if err != nil {
		return err
	}
	if err = fn(tx, name); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SendDM(ctx context.Context, p dm.Pair, raw string) error {
	body, err := dm.Body(raw)
	if err != nil {
		return err
	}
	return s.withPair(ctx, p, func(tx *sql.Tx, _ string) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO direct_messages(office_id,sender,recipient,body,sent)
 VALUES(?,?,?,?,UNIX_TIMESTAMP(CURRENT_TIMESTAMP(3))*1000)`, p.Office, p.Self, p.Peer, body)
		return err
	})
}

func (s *Store) History(ctx context.Context, p dm.Pair, before int64) (dm.Page, error) {
	page := dm.Page{Messages: []dm.Message{}}
	err := s.withPair(ctx, p, func(tx *sql.Tx, name string) error {
		page.Name = name
		rows, err := tx.QueryContext(ctx, `SELECT id,sender,body,sent FROM direct_messages
 WHERE office_id=? AND ((sender=? AND recipient=?) OR (sender=? AND recipient=?))
 AND (?=0 OR id<?) ORDER BY id DESC LIMIT ?`, p.Office, p.Self, p.Peer, p.Peer, p.Self, before, before, dm.PageSize+1)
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
			if err := rows.Scan(&m.ID, &m.Sender, &m.Body, &m.Sent); err != nil {
				return err
			}
			page.Messages = append(page.Messages, m)
		}
		slices.Reverse(page.Messages)
		return rows.Err()
	})
	return page, err
}
