package repository

import (
	"database/sql"
	"emx/model"
	_ "github.com/mattn/go-sqlite3"
)

type SQLiteWalletRepository struct {
	db *sql.DB
}

func NewSQLiteWalletRepository(dbPath string) (*SQLiteWalletRepository, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	schema := `
	CREATE TABLE IF NOT EXISTS transactions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL,
		type TEXT NOT NULL,
		amount INTEGER NOT NULL,
		timestamp DATETIME NOT NULL
	);`

	_, err = db.Exec(schema)
	if err != nil {
		return nil, err
	}

	return &SQLiteWalletRepository{db: db}, nil
}

func (r *SQLiteWalletRepository) SaveTrx(tx model.Tansection) error {
	query := `
	INSERT INTO transactions (user_id, type, amount, timestamp)
	VALUES (?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, tx.UserID, tx.Type, tx.Amount, tx.TimeStanmp)
	return err
}

func (r *SQLiteWalletRepository) GetBalance(userID string) int64 {
	query := `
	SELECT COALESCE(SUM(
		CASE
			WHEN type = 'Deposit' THEN amount
			WHEN type = 'Payment' THEN -amount
		END
	), 0)
	FROM transactions WHERE user_id = ?
	`

	var balance int64
	_ = r.db.QueryRow(query, userID).Scan(&balance)
	return balance
}

func (r *SQLiteWalletRepository) GetHistory(userID string) []model.Tansection {
	query := `
	SELECT id, user_id, type, amount, timestamp
	FROM transactions
	WHERE user_id = ?
	ORDER BY id ASC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var history []model.Tansection
	for rows.Next() {
		var tx model.Tansection
		err := rows.Scan(&tx.ID, &tx.UserID, &tx.Type, &tx.Amount, &tx.TimeStanmp)
		if err == nil {
			history = append(history, tx)
		}
	}

	return history
}
