package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionCookie = "session"
const sessionDuration = 24 * time.Hour

// 合言葉も、DBにはハッシュで保存する
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// POST /api/login
func login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "送信された内容が正しくありません", http.StatusBadRequest)
		return
	}

	var userID int
	var hash string
	err := db.QueryRow(
		"SELECT id, password_hash FROM users WHERE username = ?", input.Username,
	).Scan(&userID, &hash)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "ログインできませんでした", http.StatusInternalServerError)
		return
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.Password)) != nil {
		http.Error(w, "ユーザー名かパスワードが違います", http.StatusUnauthorized)
		return
	}

	token := rand.Text()
	expires := time.Now().Add(sessionDuration)
	_, err = db.Exec(
		"INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)",
		hashToken(token), userID, expires.Unix(),
	)
	if err != nil {
		http.Error(w, "ログインできませんでした", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/logout
func logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		_, err := db.Exec("DELETE FROM sessions WHERE token_hash = ?", hashToken(cookie.Value))
		if err != nil {
			http.Error(w, "ログアウトできませんでした", http.StatusInternalServerError)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// ログイン中のユーザー名を調べる
func currentUser(r *http.Request) (string, error) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", err
	}
	var username string
	err = db.QueryRow(`
		SELECT users.username FROM sessions
		JOIN users ON users.id = sessions.user_id
		WHERE sessions.token_hash = ? AND sessions.expires_at > ?`,
		hashToken(cookie.Value), time.Now().Unix(),
	).Scan(&username)
	return username, err
}

// GET /api/me
func me(w http.ResponseWriter, r *http.Request) {
	username, err := currentUser(r)
	if err != nil {
		http.Error(w, "ログインしていません", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"username": username})
}
