package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	_ "modernc.org/sqlite"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var db *sql.DB

// UsersStore は /users ハンドラが利用するデータ取得の抽象です。
type UsersStore interface {
	ListUsers(ctx context.Context) ([]User, error)
}

type sqliteUsersStore struct {
	db *sql.DB
}

func (s sqliteUsersStore) ListUsers(ctx context.Context) ([]User, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}

	rows, err := s.db.QueryContext(ctx, "SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

type serverConfig struct {
	CORSAllowOrigin string
}

func main() {
	var err error
	if err := os.MkdirAll("/workspace/app/data", 0o755); err != nil {
		log.Fatal(err)
	}

	// ファイルDBを使うことで、コンテナ再起動後もデータを保持できる。
	db, err = sql.Open("sqlite", "file:/workspace/app/data/app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	// 2. テスト用のテーブル作成とデータ挿入
	if err := initDatabase(); err != nil {
		log.Fatal(err)
	}

	// 3. ルーティングの設定（`http.NewServeMux()` を使う）
	handler := buildHandler(loadServerConfig(), sqliteUsersStore{db: db})

	// 4. サーバーの起動（ポート8080で待機）
	log.Println("Server started on http://localhost:8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}

// buildHandler は NewServeMux でルータを作り、ミドルウェアを適用して返します。
func buildHandler(cfg serverConfig, usersStore UsersStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealth)
	mux.HandleFunc("/users", handleUsers(usersStore))

	// ミドルウェア適用（内側が先に処理される）
	return corsMiddleware(cfg.CORSAllowOrigin)(loggingMiddleware(requestIDMiddleware(mux)))
}

func loadServerConfig() serverConfig {
	origin := os.Getenv("CORS_ALLOW_ORIGIN")
	if origin == "" {
		origin = "*"
	}
	return serverConfig{CORSAllowOrigin: origin}
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleUsers(store UsersStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		users, err := store.ListUsers(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(users); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// サンプルデータを入れるための補助関数
func initDatabase() error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT NOT NULL
		);
	`)
	if err != nil {
		return err
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	_, err = db.Exec(`
		INSERT INTO users (name, email)
		VALUES
			('Alice', 'alice@example.com'),
			('Bob', 'bob@example.com');
	`)
	return err
}