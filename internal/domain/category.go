// internal/domain/category.go

package domain

type Category struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	Name      string `json:"name"`
	ColorCode string `json:"colorCode"`
}
