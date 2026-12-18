package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID           string
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

func GetUserByID(ctx context.Context, userID string) (*User, error) {
	var user User

	err := Pool.QueryRow(
		ctx,
		`
        SELECT id, first_name, last_name, email, password_hash, role
        FROM users
        WHERE id = $1
        `,
		userID,
	).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

var ErrUserNotFound = errors.New("user not found")

func GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User

	err := Pool.QueryRow(
		ctx,
		`
        SELECT id, first_name, last_name, email, password_hash, role 
        FROM users
        WHERE email = $1
        `,
		email,
	).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}

		return nil, err
	}

	return &user, nil
}

func GetUsers(ctx context.Context) ([]User, error) {
	rows, err := Pool.Query(
		ctx,
		`
        SELECT id, first_name, last_name, email, created_at
        FROM users
        `,
	)
	if err != nil {
		return nil, err
	}
	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(
			&user.ID,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	cmd, err := Pool.Exec(
		ctx,
		`
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
		`,
		passwordHash, userID,
	)
	if err == nil && cmd.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return err
}

func UpdateUser(ctx context.Context, userID, firstName, lastName, email string) error {
	cmd, err := Pool.Exec(
		ctx,
		`
		UPDATE users
		SET first_name = $1, last_name = $2, email = $3
		WHERE id = $4
		`,
		firstName, lastName, email, userID,
	)
	if err == nil && cmd.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return err
}

func UpdateUserByID(ctx context.Context, id string, firstName, lastName, email *string, createdAt *time.Time) error {
	query := `UPDATE users SET `
	args := []any{}
	argIdx := 1
	sets := []string{}

	if firstName != nil {
		sets = append(sets, fmt.Sprintf("first_name = $%d", argIdx))
		args = append(args, *firstName)
		argIdx++
	}
	if lastName != nil {
		sets = append(sets, fmt.Sprintf("last_name = $%d", argIdx))
		args = append(args, *lastName)
		argIdx++
	}
	if email != nil {
		sets = append(sets, fmt.Sprintf("email = $%d", argIdx))
		args = append(args, *email)
		argIdx++
	}
	if createdAt != nil {
		sets = append(sets, fmt.Sprintf("created_at = $%d", argIdx))
		args = append(args, *createdAt)
		argIdx++
	}

	if len(sets) == 0 {
		return nil
	}

	query += strings.Join(sets, ", ")
	query += fmt.Sprintf(" WHERE id = $%d", argIdx)
	args = append(args, id)

	cmd, err := Pool.Exec(ctx, query, args...)
	if err == nil && cmd.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return err
}

func DeleteUser(ctx context.Context, id string) error {
	cmd, err := Pool.Exec(
		ctx,
		`
		DELETE FROM users WHERE id = $1
		`,
		id,
	)
	if err == nil && cmd.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return err
}

func AddUser(ctx context.Context, user *User) error {
	err := Pool.QueryRow(
		ctx,
		`
		INSERT INTO users (
			first_name,
			last_name,
			email,
			password_hash,
			role
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
		`,
		user.FirstName,
		user.LastName,
		user.Email,
		user.PasswordHash,
		user.Role,
	).Scan(&user.ID)
	if err != nil {
		return err
	}
	return nil
}
