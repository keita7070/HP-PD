package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

// 管理者アカウントを作る
func createAdmin(username string) error {
	fmt.Print("パスワード（5文字以上の英数字）: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return err
	}
	if len(password) < 5 {
		return errors.New("パスワードは5文字以上にしてください")
	}

	// パスワードを、元に戻せない文字列に変える
	hash, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		"INSERT INTO users (username, password_hash) VALUES (?, ?)",
		username, string(hash),
	)
	return err
}
