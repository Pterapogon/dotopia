package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Store interface {
	Create(context.Context, string, []byte) (User, error)
	Lookup(context.Context, string) (User, []byte, error)
	Start(context.Context, int64, [32]byte, time.Time) error
	Current(context.Context, [32]byte, time.Time) (User, error)
	Revoke(context.Context, [32]byte) error
}

type Service struct {
	Store Store
	dummy []byte
}

func New(store Store) (*Service, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Service{Store: store, dummy: dummy}, nil
}

func (s *Service) Register(ctx context.Context, address, password string) (User, error) {
	email, err := Address(address)
	if err != nil || ValidatePassword(password) != nil {
		return User{}, ErrInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	return s.Store.Create(ctx, email, hash)
}

func (s *Service) Login(ctx context.Context, address, password string) (User, error) {
	email, err := Address(address)
	if err != nil || ValidatePassword(password) != nil {
		return User{}, ErrDenied
	}
	u, hash, err := s.Store.Lookup(ctx, email)
	if err != nil && !errors.Is(err, ErrDenied) {
		return User{}, err
	}
	if len(hash) == 0 {
		_ = bcrypt.CompareHashAndPassword(s.dummy, []byte(password))
		return User{}, ErrDenied
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return User{}, ErrDenied
	}
	return u, nil
}

const Lifetime = 12 * time.Hour

func (s *Service) Start(ctx context.Context, u User) (string, error) {
	token := rand.Text()
	if err := s.Store.Start(ctx, u.ID, sha256.Sum256([]byte(token)), time.Now().UTC().Add(Lifetime)); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Current(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrDenied
	}
	return s.Store.Current(ctx, sha256.Sum256([]byte(token)), time.Now().UTC())
}
func (s *Service) Revoke(ctx context.Context, token string) error {
	return s.Store.Revoke(ctx, sha256.Sum256([]byte(token)))
}
