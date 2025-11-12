package model

import "time"

// Сourier модель данных для получения курьера
type Courier struct {
	ID        int  
	Name      string
	Phone     string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}