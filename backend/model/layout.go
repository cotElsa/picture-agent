package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// 1. 定义 JSON 内部最细粒度的结构
type LayoutElement struct {
	Label         string    `json:"label"`
	CnName        string    `json:"cn_name"`
	BoxNormalized []float64 `json:"box_normalized"` // [x, y, w, h]
	Description   string    `json:"description"`
}

// 2. 定义完整的 structure_data 结构
type StructureData struct {
	ImageID     string          `json:"image_id"`
	LayoutStyle string          `json:"layout_style"`
	Width       int             `json:"width"`
	Height      int             `json:"height"`
	Elements    []LayoutElement `json:"elements"`
}

// 实现 GORM 接口：存入数据库
func (s StructureData) Value() (driver.Value, error) {
	return json.Marshal(s)
}

// 实现 GORM 接口：从数据库读取
func (s *StructureData) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, &s)
}

// 3. 数据库表模型
type LayoutTemplate struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	LayoutID      string        `gorm:"unique" json:"layout_id"`
	Name          string        `json:"name"`
	StructureData StructureData `gorm:"type:jsonb" json:"structure_data"`
}