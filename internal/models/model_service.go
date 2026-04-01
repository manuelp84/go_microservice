package models

type Service struct {
	ServiceID string  `gorm:"primaryKey" json:"service_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
}
