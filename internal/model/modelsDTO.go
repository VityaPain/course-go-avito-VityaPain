package model

// CourierCreateRequest запрос на создание курьера
type CourierCreateRequest struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}

// CourierUpdateRequest запрос на обновление курьера
type CourierUpdateRequest struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Status string `json:"status"`
}