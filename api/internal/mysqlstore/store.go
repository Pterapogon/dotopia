package mysqlstore

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"

	"dotopia/api/internal/account"
	"github.com/go-sql-driver/mysql"
)

type Store struct{ db *sql.DB }

var _ account.Store = (*Store)(nil)

func Open(ctx context.Context, password string) (*Store, error) {
	if password == "" {
		return nil, errors.New("missing database configuration")
	}
	cfg := mysql.NewConfig()
	cfg.User, cfg.Passwd, cfg.DBName = "dotopia", password, "dotopia"
	cfg.Net, cfg.Addr = "tcp", "mysql:3306"
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 5*time.Second, 5*time.Second, 5*time.Second
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(3 * time.Minute)
	schema := []string{
		`CREATE TABLE IF NOT EXISTS users (
   id BIGINT PRIMARY KEY AUTO_INCREMENT,
   email VARCHAR(254) COLLATE utf8mb4_bin NOT NULL UNIQUE,
   password_hash VARBINARY(100),
   created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
  ) DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS avatars (
 user_id BIGINT PRIMARY KEY, color VARCHAR(16) NOT NULL DEFAULT '', pet VARCHAR(16) NOT NULL DEFAULT '',
 kind VARCHAR(16) NOT NULL DEFAULT '', hat VARCHAR(16) NOT NULL DEFAULT '',
 outfit VARCHAR(16) NOT NULL DEFAULT '', hair_style VARCHAR(16) NOT NULL DEFAULT '', hair_color VARCHAR(16) NOT NULL DEFAULT '',
 FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
 )`,
		`CREATE TABLE IF NOT EXISTS profiles (
 user_id BIGINT PRIMARY KEY, display_name VARCHAR(60) NOT NULL,
 FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
 ) DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS google_identities (
   subject VARBINARY(255) PRIMARY KEY,
   user_id BIGINT NOT NULL UNIQUE,
   FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
  )`,
		`CREATE TABLE IF NOT EXISTS sessions (
   digest BINARY(32) PRIMARY KEY,
   user_id BIGINT NOT NULL,
   expires_at DATETIME(6) NOT NULL,
   INDEX (expires_at),
   FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
  )`,
	}
	schema = append(schema, spaceSchema...)
	schema = append(schema, inviteSchema, dmSchema)
	for _, ddl := range append(schema, groupSchema...) {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			db.Close()
			return nil, err
		}
	}
	conn, err := db.Conn(ctx)
	if err == nil {
		err = upgradeAvatars(ctx, conn)
		conn.Close()
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

// Read only metadata. Older installations may have just color and pet.
func upgradeAvatars(ctx context.Context, conn *sql.Conn) error {
	rows, err := conn.QueryContext(ctx, "SELECT * FROM avatars LIMIT 0")
	if err != nil {
		return err
	}
	columns, err := rows.Columns()
	closeErr := rows.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	for _, column := range []string{"kind", "hat", "hair_style", "hair_color", "outfit"} {
		if slices.Contains(columns, column) {
			continue
		}
		_, err := conn.ExecContext(ctx, "ALTER TABLE avatars ADD COLUMN "+column+" VARCHAR(16) NOT NULL DEFAULT ''")
		// Another instance may have added the column since the metadata read.
		var sqlErr *mysql.MySQLError
		if err != nil && !(errors.As(err, &sqlErr) && sqlErr.Number == 1060) {
			return err
		}
	}
	return nil
}

func (s *Store) Close() error { return s.db.Close() }

func conflict(err error) error {
	var e *mysql.MySQLError
	if errors.As(err, &e) && e.Number == 1062 {
		return account.ErrConflict
	}
	return err
}

func (s *Store) Create(ctx context.Context, email string, hash []byte) (account.User, error) {
	res, err := s.db.ExecContext(ctx, "INSERT INTO users(email,password_hash) VALUES (?,?)", email, hash)
	if err != nil {
		return account.User{}, conflict(err)
	}
	id, err := res.LastInsertId()
	return account.User{ID: id, Email: email}, err
}

func (s *Store) Lookup(ctx context.Context, email string) (account.User, []byte, error) {
	var u account.User
	var hash []byte
	err := s.db.QueryRowContext(ctx, "SELECT id,email,password_hash FROM users WHERE email=?", email).Scan(&u.ID, &u.Email, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		err = account.ErrDenied
	}
	return u, hash, err
}

func (s *Store) Start(ctx context.Context, id int64, digest [32]byte, expires time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<=UTC_TIMESTAMP(6) LIMIT 100"); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessions(digest,user_id,expires_at) VALUES (?,?,?)", digest[:], id, expires)
	return err
}

func (s *Store) Current(ctx context.Context, digest [32]byte, now time.Time) (account.User, error) {
	var u account.User
	err := s.db.QueryRowContext(ctx, `SELECT u.id,u.email,COALESCE(p.display_name,''),COALESCE(a.color,''),COALESCE(a.pet,''),COALESCE(a.kind,''),COALESCE(a.hat,''),COALESCE(a.hair_style,''),COALESCE(a.hair_color,''),COALESCE(a.outfit,'')
 FROM users u JOIN sessions s ON u.id=s.user_id LEFT JOIN profiles p ON u.id=p.user_id LEFT JOIN avatars a ON a.user_id=u.id
 WHERE s.digest=? AND s.expires_at>?`, digest[:], now).Scan(&u.ID, &u.Email, &u.DisplayName, &u.AvatarColor, &u.Pet, &u.AvatarKind, &u.Hat, &u.HairStyle, &u.HairColor, &u.Outfit)
	if errors.Is(err, sql.ErrNoRows) {
		err = account.ErrDenied
	}
	return u, err
}

func (s *Store) Revoke(ctx context.Context, digest [32]byte) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE digest=?", digest[:])
	return err
}

func (s *Store) SaveDisplayName(ctx context.Context, user int64, name string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO profiles(user_id,display_name) VALUES(?,?)
 ON DUPLICATE KEY UPDATE display_name=?`, user, name, name)
	return err
}

func (s *Store) SaveAvatar(ctx context.Context, user int64, change account.Avatar) error {
	if !change.ValidChange() {
		return account.ErrInvalid
	}
	// Column names are fixed here. Values always use query parameters.
	var column, value string
	switch {
	case change.AvatarKind != "":
		column, value = "kind", change.AvatarKind
	case change.Hat != "":
		column, value = "hat", change.Hat
	case change.AvatarColor != "":
		column, value = "color", change.AvatarColor
	case change.Outfit != "":
		column, value = "outfit", change.Outfit
	case change.HairStyle != "":
		column, value = "hair_style", change.HairStyle
	case change.HairColor != "":
		column, value = "hair_color", change.HairColor
	case change.Pet != "":
		column, value = "pet", change.Pet
	default:
		return account.ErrInvalid
	}
	if value == "none" {
		value = ""
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO avatars(user_id,"+column+") VALUES(?,?) ON DUPLICATE KEY UPDATE "+column+"=?", user, value, value)
	return err
}
