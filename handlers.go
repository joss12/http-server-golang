package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CreateUserRequest struct {
	Name string `json:"name"`
}

var (
	users = []User{
		{ID: 1, Name: "Eddy"},
		{ID: 2, Name: "Grace"},
		{ID: 3, Name: "Stan"},
	}
	mu sync.Mutex
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("OK"))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	_ = writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleListUsers(w, r)
	case http.MethodPost:
		handleCreateUser(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func handleListUsers(w http.ResponseWriter, r *http.Request) {
	nameFilter := strings.TrimSpace(r.URL.Query().Get("name"))

	mu.Lock()
	defer mu.Unlock()

	if nameFilter == "" {
		_ = writeJSON(w, http.StatusOK, users)
		return
	}

	filtered := make([]User, 0)
	for _, user := range users {
		if strings.EqualFold(user.Name, nameFilter) {
			filtered = append(filtered, user)
		}
	}

	_ = writeJSON(w, http.StatusOK, filtered)
}

func handleCreateUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req CreateUserRequest

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for _, user := range users {
		if strings.EqualFold(user.Name, req.Name) {
			http.Error(w, "user already exists", http.StatusConflict)
			return
		}
	}

	newUser := User{
		ID:   len(users) + 1,
		Name: req.Name,
	}

	users = append(users, newUser)

	_ = writeJSON(w, http.StatusCreated, newUser)
}

func quoteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	quote, err := fetchQuote(ctx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "timeout", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "failed to fetch quote", http.StatusBadGateway)
		return
	}
	_ = writeJSON(w, http.StatusOK, quote)
}
