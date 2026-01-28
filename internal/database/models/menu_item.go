package models

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// MenuItem represents a dish/item on the restaurant menu
type MenuItem struct {
	ID          int             `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string          `gorm:"not null;size:100" json:"name" validate:"required,min=1,max=100"`
	Price       decimal.Decimal `gorm:"type:decimal(10,2);not null" json:"price"`
	Category    string          `gorm:"not null" json:"category" validate:"required,oneof=appetizer main dessert drink side"`
	Description *string         `gorm:"type:text" json:"description,omitempty"`
	IsAvailable bool            `gorm:"default:true" json:"is_available"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   gorm.DeletedAt  `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate is a GORM hook
func (m *MenuItem) BeforeCreate(tx *gorm.DB) error {
	// GORM handles timestamps automatically
	return nil
}

// BeforeUpdate is a GORM hook
func (m *MenuItem) BeforeUpdate(tx *gorm.DB) error {
	// GORM handles timestamps automatically
	return nil
}

// IsDeleted checks if the record is soft deleted
func (m *MenuItem) IsDeleted() bool {
	return m.DeletedAt.Valid
}

// TableName returns the table name for this model
func (MenuItem) TableName() string {
	return "menu_items"
}

// String returns a string representation of the menu item
func (m *MenuItem) String() string {
	status := "active"
	if m.IsDeleted() {
		status = "deleted"
	}
	return fmt.Sprintf("MenuItem{ID: %d, Name: %s, Price: %s, Category: %s, Status: %s}",
		m.ID, m.Name, m.Price.String(), m.Category, status)
}


