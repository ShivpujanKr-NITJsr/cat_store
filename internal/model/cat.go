package model

type Cat struct {
	Id    int     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name  string  `json:"name"`
	Color string  `json:"color"`
	Breed string  `json:"breed"`
	Price float64 `json:"price"`
}
