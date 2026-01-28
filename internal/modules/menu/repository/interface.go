package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"gorm.io/gorm"

	"github.com/Zughayyar/agora-server/internal/cache"
	"github.com/Zughayyar/agora-server/internal/database/models"
)

const (
	// Cache keys
	MenuItemKeyPrefix = "menu_item:"
	MenuItemsAllKey   = "menu_items:all"
	MenuItemsByCategoryPrefix = "menu_items:category:"
	MenuItemsAvailableKey = "menu_items:available"
	MenuItemsDeletedKey = "menu_items:deleted"

	// Cache expiration
	MenuItemExpiration = 10 * time.Minute
)

// Cache metrics
var (
	cacheHits   int64
	cacheMisses int64
)

// GetCacheMetrics returns cache hit/miss statistics
func GetCacheMetrics() (hits, misses int64) {
	return atomic.LoadInt64(&cacheHits), atomic.LoadInt64(&cacheMisses)
}

// MenuItemRepository defines the interface for menu item data operations
type MenuItemRepository interface {
	Create(ctx context.Context, item *models.MenuItem) error
	GetByID(ctx context.Context, id int) (*models.MenuItem, error)
	GetByIDWithDeleted(ctx context.Context, id int) (*models.MenuItem, error)
	GetAll(ctx context.Context) ([]models.MenuItem, error)
	GetAllWithDeleted(ctx context.Context) ([]models.MenuItem, error)
	GetByCategory(ctx context.Context, category string) ([]models.MenuItem, error)
	GetAvailable(ctx context.Context) ([]models.MenuItem, error)
	GetDeleted(ctx context.Context) ([]models.MenuItem, error)
	Search(ctx context.Context, query string) ([]models.MenuItem, error)
	Update(ctx context.Context, item *models.MenuItem) error
	SoftDelete(ctx context.Context, id int) error
	ForceDelete(ctx context.Context, id int) error
	Restore(ctx context.Context, id int) error
}

// menuItemRepositoryImpl implements MenuItemRepository
type menuItemRepositoryImpl struct {
	db    *gorm.DB
	cache cache.Cache
}

// NewMenuItemRepository creates a new menu item repository
func NewMenuItemRepository(db *gorm.DB, cache cache.Cache) MenuItemRepository {
	return &menuItemRepositoryImpl{
		db:    db,
		cache: cache,
	}
}

// Create inserts a new menu item
func (r *menuItemRepositoryImpl) Create(ctx context.Context, item *models.MenuItem) error {
	err := r.db.WithContext(ctx).Create(item).Error
	if err != nil {
		return err
	}

	// Invalidate cache
	if r.cache != nil {
		r.invalidateMenuItemCaches(ctx, item.ID)
	}

	return nil
}

// invalidateMenuItemCaches invalidates related caches
func (r *menuItemRepositoryImpl) invalidateMenuItemCaches(ctx context.Context, itemID int) {
	keys := []string{
		fmt.Sprintf("%s%d", MenuItemKeyPrefix, itemID),
		MenuItemsAllKey,
		MenuItemsAvailableKey,
		MenuItemsDeletedKey,
	}

	for _, key := range keys {
		r.cache.Delete(ctx, key)
	}

	// Also invalidate category caches (we'd need to know the category, but for simplicity, skip or use a pattern)
}

// GetByID retrieves a menu item by ID (excludes soft-deleted)
func (r *menuItemRepositoryImpl) GetByID(ctx context.Context, id int) (*models.MenuItem, error) {
	key := fmt.Sprintf("%s%d", MenuItemKeyPrefix, id)

	// Try cache first
	if r.cache != nil {
		if cached, err := r.cache.Get(ctx, key); err == nil && cached != "" {
			var item models.MenuItem
			if err := json.Unmarshal([]byte(cached), &item); err == nil {
				atomic.AddInt64(&cacheHits, 1)
				return &item, nil
			}
		}
		atomic.AddInt64(&cacheMisses, 1)
	}

	// Get from DB
	var item models.MenuItem
	err := r.db.WithContext(ctx).First(&item, id).Error
	if err != nil {
		return nil, err
	}

	// Cache the result
	if r.cache != nil {
		if data, err := json.Marshal(item); err == nil {
			r.cache.Set(ctx, key, string(data), MenuItemExpiration)
		}
	}

	return &item, nil
}

// GetByIDWithDeleted retrieves a menu item by ID (includes soft-deleted)
func (r *menuItemRepositoryImpl) GetByIDWithDeleted(ctx context.Context, id int) (*models.MenuItem, error) {
	var item models.MenuItem
	err := r.db.WithContext(ctx).Unscoped().First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// GetAll retrieves all active menu items
func (r *menuItemRepositoryImpl) GetAll(ctx context.Context) ([]models.MenuItem, error) {
	// Try cache first
	if r.cache != nil {
		if cached, err := r.cache.Get(ctx, MenuItemsAllKey); err == nil && cached != "" {
			var items []models.MenuItem
			if err := json.Unmarshal([]byte(cached), &items); err == nil {
				atomic.AddInt64(&cacheHits, 1)
				return items, nil
			}
		}
		atomic.AddInt64(&cacheMisses, 1)
	}

	// Get from DB
	var items []models.MenuItem
	err := r.db.WithContext(ctx).Find(&items).Error
	if err != nil {
		return nil, err
	}

	// Cache the result
	if r.cache != nil {
		if data, err := json.Marshal(items); err == nil {
			r.cache.Set(ctx, MenuItemsAllKey, string(data), MenuItemExpiration)
		}
	}

	return items, nil
}

// GetAllWithDeleted retrieves all menu items including soft-deleted
func (r *menuItemRepositoryImpl) GetAllWithDeleted(ctx context.Context) ([]models.MenuItem, error) {
	var items []models.MenuItem
	err := r.db.WithContext(ctx).Unscoped().Find(&items).Error
	return items, err
}

// GetByCategory retrieves menu items by category
func (r *menuItemRepositoryImpl) GetByCategory(ctx context.Context, category string) ([]models.MenuItem, error) {
	var items []models.MenuItem
	err := r.db.WithContext(ctx).Where("category = ?", category).Find(&items).Error
	return items, err
}

// GetAvailable retrieves only available menu items
func (r *menuItemRepositoryImpl) GetAvailable(ctx context.Context) ([]models.MenuItem, error) {
	var items []models.MenuItem
	err := r.db.WithContext(ctx).Where("is_available = ?", true).Find(&items).Error
	return items, err
}

// GetDeleted retrieves soft-deleted menu items
func (r *menuItemRepositoryImpl) GetDeleted(ctx context.Context) ([]models.MenuItem, error) {
	var items []models.MenuItem
	err := r.db.WithContext(ctx).Unscoped().Where("deleted_at IS NOT NULL").Find(&items).Error
	return items, err
}

// Search searches menu items by name or description
func (r *menuItemRepositoryImpl) Search(ctx context.Context, query string) ([]models.MenuItem, error) {
	var items []models.MenuItem
	searchPattern := "%" + query + "%"
	err := r.db.WithContext(ctx).Where("(name ILIKE ? OR description ILIKE ?) AND deleted_at IS NULL", searchPattern, searchPattern).Find(&items).Error
	return items, err
}

// Update updates a menu item
func (r *menuItemRepositoryImpl) Update(ctx context.Context, item *models.MenuItem) error {
	err := r.db.WithContext(ctx).Save(item).Error
	if err != nil {
		return err
	}

	// Invalidate cache
	if r.cache != nil {
		r.invalidateMenuItemCaches(ctx, item.ID)
	}

	return nil
}

// SoftDelete soft deletes a menu item
func (r *menuItemRepositoryImpl) SoftDelete(ctx context.Context, id int) error {
	err := r.db.WithContext(ctx).Delete(&models.MenuItem{}, id).Error
	if err != nil {
		return err
	}

	// Invalidate cache
	if r.cache != nil {
		r.invalidateMenuItemCaches(ctx, id)
	}

	return nil
}

// ForceDelete permanently deletes a menu item
func (r *menuItemRepositoryImpl) ForceDelete(ctx context.Context, id int) error {
	err := r.db.WithContext(ctx).Unscoped().Delete(&models.MenuItem{}, id).Error
	if err != nil {
		return err
	}

	// Invalidate cache
	if r.cache != nil {
		r.invalidateMenuItemCaches(ctx, id)
	}

	return nil
}

// Restore restores a soft-deleted menu item
func (r *menuItemRepositoryImpl) Restore(ctx context.Context, id int) error {
	err := r.db.WithContext(ctx).Unscoped().Model(&models.MenuItem{}).Where("id = ?", id).Update("deleted_at", nil).Error
	if err != nil {
		return err
	}

	// Invalidate cache
	if r.cache != nil {
		r.invalidateMenuItemCaches(ctx, id)
	}

	return nil
}