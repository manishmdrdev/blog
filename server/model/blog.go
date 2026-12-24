package model

type Blog struct {
	Id    int64  `json:"id" gorm:"primaryKey"`
	Tilte string `json:"title" gorm:"not null; column:title; size:255" `
	Post  string `json:"post" gorm:"not null; column:post; size:255" `
}
