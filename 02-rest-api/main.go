package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *pgx.Conn

func main() {
	// Neon Tech connection string
	err := godotenv.Load()
	if err != nil {
		log.Println(".env faylı tapılmadı, sistem environment variable-larından oxunacaq")
	}

	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		connString = "postgres://username:password@ep-xxx-xxx.region.neon.tech/dbname?sslmode=require"
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		log.Fatalf("Verilənlər bazasına bağlanmaq mümkün olmadı: %v", err)
	}
	defer conn.Close(ctx)

	db = conn
	fmt.Println("Neon Tech verilənlər bazasına uğurla bağlandı!")

	fmt.Println("Server başladı")
	http.HandleFunc("/users", UsersHandler)
	http.HandleFunc("/users/", GetUserByIDHandler)
	http.HandleFunc("/users", CreateUserHandler)

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server xətası:", err)
	}
}

func UsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	ctx := context.Background()
	rows, err := db.Query(ctx, "SELECT id, name, email FROM users")
	if err != nil {
		log.Printf("Verilənlər bazası sorğusu xətası: %v", err)
		http.Error(w, "Verilənlər bazası xətası", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			log.Printf("Məlumat oxuma xətası: %v", err)
			http.Error(w, "Məlumat oxuma xətası", http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		log.Printf("Rows xətası: %v", err)
		http.Error(w, "Verilənlər bazası xətası", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(users)
	if err != nil {
		log.Printf("JSON encoding xətası: %v", err)
		http.Error(w, "JSON error", http.StatusInternalServerError)
		return
	}
}
func GetUserByIDHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fmt.Println("r.URL--------------", r.URL.Path)
	path := r.URL.Path
	idStr := strings.TrimPrefix(path, "/users/")

	fmt.Println("r.URL--------------", idStr)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Yanlış ID formatı", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	ctx := context.Background()

	var user User

	err = db.QueryRow(ctx, "SELECT id, name, email FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "İstifadəçi tapılmadı", http.StatusNotFound)
			return
		}
		log.Printf("Verilənlər bazası sorğusu xətası: %v", err)
		http.Error(w, "Verilənlər bazası xətası", http.StatusInternalServerError)
		return
	}

	err = json.NewEncoder(w).Encode(user)
	if err != nil {
		log.Printf("JSON encoding xətası: %v", err)
		http.Error(w, "JSON error", http.StatusInternalServerError)
		return
	}
}

func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req User

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Email == "" {
		http.Error(w, "name, email, password required", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var created User
	err = db.QueryRow(ctx, `
		INSERT INTO users (name, email)
		VALUES ($1, $2, $3)
		RETURNING id, name, email
	`, req.Name, req.Email).Scan(&created.ID, &created.Name, &created.Email)

	if err != nil {

		log.Printf("DB insert error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Printf("JSON encode error: %v", err)
		http.Error(w, "JSON error", http.StatusInternalServerError)
		return
	}
}
