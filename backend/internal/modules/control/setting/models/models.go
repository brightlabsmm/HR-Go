package models

import "time"

type PlatformSetting struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	SettingKey   string    `gorm:"column:setting_key"`
	SettingValue string    `gorm:"column:setting_value"`
	Description  *string   `gorm:"column:description"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (PlatformSetting) TableName() string { return "platform_settings" }
