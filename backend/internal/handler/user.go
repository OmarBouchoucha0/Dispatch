package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/OmarBouchoucha0/Dispatch/backend/internal/auth"
	"github.com/OmarBouchoucha0/Dispatch/backend/internal/db"
	"golang.org/x/crypto/bcrypt"
)

var (
	cookieSameSite http.SameSite
	cookieSecure   bool
)

func init() {
	// Dev-friendly default: logins work over plain HTTP from localhost or
	// another machine on the LAN. Set PROD=true when serving over HTTPS to
	// use cross-site, secure cookies instead.
	cookieSameSite = http.SameSiteLaxMode
	cookieSecure = false

	if os.Getenv("PROD") == "true" {
		cookieSameSite = http.SameSiteNoneMode
		cookieSecure = true
	}
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	return string(hash), err
}

func checkPassword(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte(password),
	)

	return err == nil
}

func validPassword(password string) bool {
	return len(password) >= 8 && len([]byte(password)) <= 72
}

type ListUsersRequest struct {
	ID        string    `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	loc := getLocation(r)
	users, err := db.GetUsers(ctx)
	if err != nil {
		slog.Error("coudnt get users", "error", err)
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	req := make([]ListUsersRequest, 0, len(users))

	for _, user := range users {
		req = append(req, ListUsersRequest{ID: user.ID, FirstName: user.FirstName, LastName: user.LastName, Email: user.Email, CreatedAt: user.CreatedAt.In(loc)})
	}

	err = json.NewEncoder(w).Encode(req)
	if err != nil {
		slog.Error("json encoding", "error", err)
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)
		return
	}
}

type CreateUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

func AddUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("json decoding", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if !validPassword(req.Password) {
		http.Error(w, "password must be 8 to 72 bytes", http.StatusBadRequest)
		return
	}
	pHash, err := hashPassword(req.Password)
	if err != nil {
		slog.Error("password hashing", "error", err)
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)
		return
	}
	user := &db.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		PasswordHash: pHash,
		Role:         "user",
	}
	err = db.AddUser(ctx, user)
	if err != nil {
		slog.Error("coudnt add user", "error", err)
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	slog.Info("user added")
	w.WriteHeader(http.StatusCreated)
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("json decoding", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	user, err := db.GetUserByEmail(ctx, req.Email)
	if err != nil {
		slog.Error("email not found", "error", err)
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	if !checkPassword(req.Password, user.PasswordHash) {
		slog.Error("password not found")
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	token, err := auth.CreateToken(user.ID, user.Role)
	if err != nil {
		slog.Error("token creation", "error", err)
		http.Error(
			w,
			"token creation",
			http.StatusInternalServerError,
		)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "login_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: cookieSameSite,
		MaxAge:   86400,
	})

	w.WriteHeader(http.StatusOK)
	slog.Info("login succesful")
}

func Signup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("json decoding", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if !validPassword(req.Password) {
		http.Error(w, "password must be 8 to 72 bytes", http.StatusBadRequest)
		return
	}
	pHash, err := hashPassword(req.Password)
	if err != nil {
		slog.Error("password hashing", "error", err)
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)
		return
	}
	user := &db.User{
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Email:        req.Email,
		PasswordHash: pHash,
		Role:         "user",
	}
	_, err = db.GetUserByEmail(ctx, user.Email)
	if err == nil {
		http.Error(w, "email already used", http.StatusUnauthorized)
		return
	}
	if !errors.Is(err, db.ErrUserNotFound) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	err = db.AddUser(ctx, user)
	if err != nil {
		slog.Error("coudnt add user", "error", err)
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	token, err := auth.CreateToken(user.ID, user.Role)
	if err != nil {
		slog.Error("token creation", "error", err)
		http.Error(
			w,
			"token creation",
			http.StatusInternalServerError,
		)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "login_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: cookieSameSite,
		MaxAge:   86400,
	})
	slog.Info("user added")
	w.WriteHeader(http.StatusCreated)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "login_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: cookieSameSite,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusOK)
}

type UpdateMeRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

func UpdateMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(auth.UserKey).(*auth.Claims)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req UpdateMeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("json decoding", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	err = db.UpdateUser(ctx, claims.UserID, req.FirstName, req.LastName, req.Email)
	if err != nil {
		slog.Error("update user", "error", err)
		http.Error(w, "failed to update user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	slog.Info("user updated")
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(auth.UserKey).(*auth.Claims)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req ChangePasswordRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("json decoding", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByID(ctx, claims.UserID)
	if err != nil {
		slog.Error("get user", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if !checkPassword(req.CurrentPassword, user.PasswordHash) {
		http.Error(w, "current password is incorrect", http.StatusUnauthorized)
		return
	}
	if !validPassword(req.NewPassword) {
		http.Error(w, "new password must be 8 to 72 bytes", http.StatusBadRequest)
		return
	}

	pHash, err := hashPassword(req.NewPassword)
	if err != nil {
		slog.Error("password hashing", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	err = db.UpdatePassword(ctx, claims.UserID, pHash)
	if err != nil {
		slog.Error("update password", "error", err)
		http.Error(w, "failed to update password", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	slog.Info("password updated")
}

type MeRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
}

func Me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(auth.UserKey).(*auth.Claims)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := db.GetUserByID(ctx, claims.UserID)
	if err != nil {
		slog.Error("get user", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := MeRequest{
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Role:      user.Role,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)

	slog.Info("auth request")
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")

	var req struct {
		FirstName *string `json:"first_name"`
		LastName  *string `json:"last_name"`
		Email     *string `json:"email"`
		CreatedAt *string `json:"created_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("json decoding", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	var createdAt *time.Time
	if req.CreatedAt != nil {
		parsed, err := time.ParseInLocation("2006-01-02 15:04:05", *req.CreatedAt, getLocation(r))
		if err != nil {
			http.Error(w, "invalid created_at format", http.StatusBadRequest)
			return
		}
		createdAt = &parsed
	}

	if err := db.UpdateUserByID(ctx, id, req.FirstName, req.LastName, req.Email, createdAt); err != nil {
		slog.Error("update user", "error", err)
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := chi.URLParam(r, "id")

	if err := db.DeleteUser(ctx, id); err != nil {
		slog.Error("delete user", "error", err)
		http.Error(w, http.StatusText(http.StatusUnprocessableEntity), http.StatusUnprocessableEntity)
		return
	}

	w.WriteHeader(http.StatusOK)
}
