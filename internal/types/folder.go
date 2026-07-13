package types

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// KnowledgeFolderRootID is the sentinel parent ID for root-level folders.
const KnowledgeFolderRootID = ""

// KnowledgeFolder represents a folder under a document knowledge base.
// It is modeled as an adjacency list (ParentID, "" = root).
type KnowledgeFolder struct {
	ID              string         `json:"id" gorm:"type:varchar(36);primaryKey"`
	SeqID           int64          `json:"seq_id" gorm:"type:bigint;uniqueIndex;autoIncrement"`
	TenantID        uint64         `json:"tenant_id"`
	KnowledgeBaseID string         `json:"knowledge_base_id" gorm:"type:varchar(36);index"`
	ParentID        string         `json:"parent_id" gorm:"type:varchar(36);index;default:''"`
	Name            string         `json:"name" gorm:"type:varchar(128);not null"`
	Path            string         `json:"path" gorm:"type:varchar(1024)"`
	Depth           int            `json:"depth" gorm:"default:0"`
	SortOrder       int            `json:"sort_order" gorm:"default:0"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at" gorm:"index"`
}

// BeforeCreate ensures SeqID is populated for SQLite where non-primary-key
// auto-increment columns are not guaranteed to work the same as PostgreSQL/MySQL.
func (f *KnowledgeFolder) BeforeCreate(tx *gorm.DB) error {
	if tx.Dialector.Name() != "sqlite" {
		return nil
	}
	if f.SeqID == 0 {
		var maxSeqID *int64
		tx.Unscoped().Model(&KnowledgeFolder{}).
			Select("MAX(seq_id)").
			Scan(&maxSeqID)
		if maxSeqID != nil {
			f.SeqID = *maxSeqID + 1
		} else {
			f.SeqID = 1
		}
	}
	return nil
}

// TableName overrides the default table name.
func (KnowledgeFolder) TableName() string {
	return "knowledge_folders"
}

// KnowledgeFolderWithStats enriches a folder with direct usage statistics for UI rendering.
type KnowledgeFolderWithStats struct {
	KnowledgeFolder
	KnowledgeCount int64 `json:"knowledge_count"`
	HasChildren    bool  `json:"has_children"`
}

// KnowledgeFolderReferenceCounts holds reference counts for a folder.
type KnowledgeFolderReferenceCounts struct {
	KnowledgeCount int64
}

// CleanKnowledgeFolderName trims surrounding whitespace and internal root markers.
func CleanKnowledgeFolderName(name string) string {
	return strings.TrimSpace(name)
}
