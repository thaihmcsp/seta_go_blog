package models

import "time"

type Post struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags" gorm:"type:text[]"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (Post) TableName() string { return "posts" }
