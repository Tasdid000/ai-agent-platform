
package memory

import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

type SQLiteStore struct {
    DB *sql.DB
}

func NewSQLite(path string) (*SQLiteStore, error) {
    db, err := sql.Open("sqlite3", path)
    if err != nil {
        return nil, err
    }
    db.Exec(`CREATE TABLE IF NOT EXISTS memory (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        input TEXT,
        output TEXT
    )`)
    return &SQLiteStore{DB: db}, nil
}

func (s *SQLiteStore) Save(in, out string) error {
    _, err := s.DB.Exec("INSERT INTO memory (input, output) VALUES (?,?)", in, out)
    return err
}

func (s *SQLiteStore) Search(query string) ([]string, error) {
    rows, err := s.DB.Query("SELECT output FROM memory WHERE input LIKE ?", "%"+query+"%")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var results []string
    for rows.Next() {
        var out string
        rows.Scan(&out)
        results = append(results, out)
    }
    return results, nil
}
