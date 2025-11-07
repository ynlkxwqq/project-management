package models

import "time"

type User struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `json:"name"`
	Email           string    `gorm:"unique" json:"email"`
	RegisteredAt    time.Time `json:"registered_at"`
	Role            string    `json:"role"`
	Tasks           []Task    `gorm:"foreignKey:AssigneeID"`
	ManagedProjects []Project `gorm:"foreignKey:ManagerID"`
}
