package domain

// Model
type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// Repository interface — kontrak yang harus dipenuhi siapapun yang jadi "storage"
type BookRepository interface {
	FindAll() ([]Book, error)
	FindByID(id string) (*Book, error)
	Create(book Book) (*Book, error)
	Update(id string, book Book) (*Book, error)
	Delete(id string) (bool, error)
}

// UseCase interface — kontrak business logic
type BookUseCase interface {
	GetAll() ([]Book, error)
	GetByID(id string) (*Book, error)
	Create(book Book) (*Book, error)
	Update(id string, book Book) (*Book, error)
	Delete(id string) error
}
