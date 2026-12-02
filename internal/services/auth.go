package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"circuloitaliano/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var dummyHash = func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-not-a-user-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return h
}()

func unauthorized() error { return &Error{401, "Credenciais inválidas ou sessão expirada."} }
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func (s *Service) CreateUser(ctx context.Context, username, name, password string) (models.User, error) {
	u := models.User{Name: strings.TrimSpace(name), Username: strings.TrimSpace(username)}
	if !text(u.Name, 150, true) || !text(u.Username, 80, true) || strings.ContainsAny(u.Username, " \r\n\t") || len(password) < 12 || len(password) > 72 {
		return u, Invalid("Nome/usuário inválidos ou senha fora de 12 a 72 bytes.")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return u, err
	}
	result, err := s.Store.DB.ExecContext(ctx, "INSERT INTO users(username,name,password_hash) VALUES(?,?,?) ON CONFLICT(username) DO NOTHING", u.Username, u.Name, string(hash))
	if err != nil {
		return u, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return u, err
	}
	if n == 0 {
		return u, conflict("Este usuário já existe; senha não foi alterada.")
	}
	u.ID, err = result.LastInsertId()
	return u, err
}
func (s *Service) Login(ctx context.Context, username, password string) (models.User, string, time.Time, error) {
	var u models.User
	var hash string
	err := s.Store.DB.QueryRowContext(ctx, "SELECT id,name,username,password_hash FROM users WHERE username=? AND active=1", username).Scan(&u.ID, &u.Name, &u.Username, &hash)
	if err != nil || !text(username, 80, true) || len(password) > 72 {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return models.User{}, "", time.Time{}, unauthorized()
	}
	if err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return models.User{}, "", time.Time{}, unauthorized()
	}
	token, expires, err := s.NewSession(ctx, u.ID)
	return u, token, expires, err
}
func (s *Service) NewSession(ctx context.Context, userID int64) (string, time.Time, error) {
	token, err := randomToken()
	if err != nil {
		return "", time.Time{}, err
	}
	now := s.Now()
	expires := now.Add(s.SessionTTL)
	tx, err := s.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", time.Time{}, err
	}
	defer func() { _ = tx.Rollback() }() // ErrTxDone is expected after a successful commit.
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<=?", now.Unix()); err != nil {
		return "", time.Time{}, err
	}
	// Bound sessions per account, preventing unbounded session table growth.
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash IN (SELECT token_hash FROM sessions WHERE user_id=? ORDER BY created_at DESC,token_hash LIMIT -1 OFFSET 99)", userID); err != nil {
		return "", time.Time{}, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at,created_at) VALUES(?,?,?,?)", tokenHash(token), userID, expires.Unix(), now.Unix()); err != nil {
		return "", time.Time{}, err
	}
	return token, expires, tx.Commit()
}
func (s *Service) Authenticate(ctx context.Context, token string) (models.User, error) {
	if len(token) != 43 {
		return models.User{}, unauthorized()
	}
	if _, err := base64.RawURLEncoding.DecodeString(token); err != nil {
		return models.User{}, unauthorized()
	}
	var u models.User
	if err := s.Store.DB.QueryRowContext(ctx, "SELECT u.id,u.name,u.username FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=? AND s.expires_at>? AND u.active=1", tokenHash(token), s.Now().Unix()).Scan(&u.ID, &u.Name, &u.Username); err != nil {
		return u, unauthorized()
	}
	return u, nil
}
func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	_, err := s.Store.DB.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=?", tokenHash(token))
	return err
}
func (s *Service) RevokeUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("usuário inválido")
	}
	_, err := s.Store.DB.ExecContext(ctx, "DELETE FROM sessions WHERE user_id=?", id)
	return err
}
