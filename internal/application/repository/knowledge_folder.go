package repository

import (
	"context"

	"github.com/Tencent/WeKnora/internal/types"
)

// SetKnowledgeFolder updates folder placement for a single knowledge entry.
func (r *knowledgeRepository) SetKnowledgeFolder(
	ctx context.Context,
	knowledgeID string,
	folderID string,
) error {
	return r.db.WithContext(ctx).
		Model(&types.Knowledge{}).
		Where("id = ?", knowledgeID).
		Update("folder_id", folderID).Error
}

func (r *knowledgeRepository) ClearKnowledgeFolderByFolderID(
	ctx context.Context,
	tenantID uint64,
	kbID string,
	folderID string,
) error {
	return r.db.WithContext(ctx).
		Model(&types.Knowledge{}).
		Where("tenant_id = ? AND knowledge_base_id = ? AND folder_id = ?", tenantID, kbID, folderID).
		Update("folder_id", "").Error
}

// GetKnowledgeFolders returns folder metadata for multiple knowledge IDs.
func (r *knowledgeRepository) GetKnowledgeFolders(
	ctx context.Context,
	knowledgeIDs []string,
) (map[string]*types.KnowledgeFolder, error) {
	result := make(map[string]*types.KnowledgeFolder)
	if len(knowledgeIDs) == 0 {
		return result, nil
	}

	type knowledgeFolderRow struct {
		KnowledgeID string `gorm:"column:knowledge_id"`
		types.KnowledgeFolder
	}

	var rows []knowledgeFolderRow
	if err := r.db.WithContext(ctx).
		Table("knowledges AS k").
		Select("k.id AS knowledge_id, f.*").
		Joins("JOIN knowledge_folders AS f ON k.folder_id = f.id").
		Where("k.id IN (?) AND k.folder_id != '' AND k.deleted_at IS NULL", knowledgeIDs).
		Find(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		folder := row.KnowledgeFolder
		result[row.KnowledgeID] = &folder
	}
	return result, nil
}
