package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hrgo/backend/internal/modules/control/setting/models"
	"hrgo/backend/internal/modules/control/setting/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	List(ctx context.Context, q request.ListSettingsQuery) ([]models.PlatformSetting, int64, error)
	FindByKey(ctx context.Context, key string) (*models.PlatformSetting, error)
	UpsertBatch(ctx context.Context, items []models.PlatformSetting) ([]models.PlatformSetting, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) List(ctx context.Context, q request.ListSettingsQuery) ([]models.PlatformSetting, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.PlatformSetting{})
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(setting_key) LIKE ? OR LOWER(setting_value) LIKE ? OR LOWER(COALESCE(description, '')) LIKE ?)", like, like, like)
	}

	cols := map[string]string{
		"key":         "setting_key",
		"settingkey":  "setting_key",
		"setting_key": "setting_key",
		"value":       "setting_value",
		"createdat":   "created_at",
		"updatedat":   "updated_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := q.Page
	if page <= 0 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 50
	}

	var items []models.PlatformSetting
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "setting_key ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) FindByKey(ctx context.Context, key string) (*models.PlatformSetting, error) {
	var item models.PlatformSetting
	err := r.db.WithContext(ctx).Where("setting_key = ?", key).Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) UpsertBatch(ctx context.Context, items []models.PlatformSetting) ([]models.PlatformSetting, error) {
	if len(items) == 0 {
		return nil, nil
	}
	now := time.Now().UTC()
	keys := make([]string, 0, len(items))
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range items {
			items[i].UpdatedAt = now
			if items[i].CreatedAt.IsZero() {
				items[i].CreatedAt = now
			}
			keys = append(keys, items[i].SettingKey)
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "setting_key"}},
				DoUpdates: clause.AssignmentColumns([]string{"setting_value", "description", "updated_at"}),
			}).Create(&items[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var saved []models.PlatformSetting
	if err := r.db.WithContext(ctx).Where("setting_key IN ?", keys).Order("setting_key ASC").Find(&saved).Error; err != nil {
		return items, nil
	}
	return saved, nil
}
