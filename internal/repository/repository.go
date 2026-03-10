package repository

import (
	"database/sql"
	"errors"

	"book-api/internal/domain"
)

type bookRepository struct {
	db *sql.DB // lowercase — unexported, akses hanya lewat interface
}

// Return type-nya domain.BookRepository (interface), bukan *bookRepository (struct)
// Ini enforce bahwa caller hanya bisa pakai method yang ada di interface
func NewBookRepository(db *sql.DB) domain.BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) FindAll() ([]domain.Book, error) {
	rows, err := r.db.Query("SELECT id, title, author, year FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []domain.Book
	for rows.Next() {
		var b domain.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Year); err != nil {
			return nil, err
		}
		books = append(books, b)
	}

	// Cek error setelah iterasi rows — wajib! rows.Next() bisa gagal di tengah
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return books, nil
}

func (r *bookRepository) FindByID(id string) (*domain.Book, error) {
	var b domain.Book
	err := r.db.QueryRow(
		"SELECT id, title, author, year FROM books WHERE id = $1", id,
	).Scan(&b.ID, &b.Title, &b.Author, &b.Year)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // not found, bukan error
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *bookRepository) Create(b domain.Book) (*domain.Book, error) {
	err := r.db.QueryRow(
		"INSERT INTO books (title, author, year) VALUES ($1, $2, $3) RETURNING id",
		b.Title, b.Author, b.Year,
	).Scan(&b.ID)

	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *bookRepository) Update(id string, b domain.Book) (*domain.Book, error) {
	result, err := r.db.Exec(
		"UPDATE books SET title=$1, author=$2, year=$3 WHERE id=$4",
		b.Title, b.Author, b.Year, id,
	)
	if err != nil {
		return nil, err
	}

	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, nil // not found
	}

	b.ID = id
	return &b, nil
}

func (r *bookRepository) Delete(id string) (bool, error) {
	result, err := r.db.Exec("DELETE FROM books WHERE id=$1", id)
	if err != nil {
		return false, err
	}

	affected, _ := result.RowsAffected()
	return affected > 0, nil
}
