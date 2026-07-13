package repository

import (
	"context"
	"strings"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"gorm.io/gorm"
)

type knowledgeFolderRepository struct {
	db *gorm.DB
}

// NewKnowledgeFolderRepository creates a new folder repository.
func NewKnowledgeFolderRepository(db *gorm.DB) interfaces.KnowledgeFolderRepository {
	return &knowledgeFolderRepository{db: db}
}

func (r *knowledgeFolderRepository) Create(ctx context.Context, folder *types.KnowledgeFolder) error {
	return r.db.WithContext(ctx).Create(folder).Error
}

func (r *knowledgeFolderRepository) Update(ctx context.Context, folder *types.KnowledgeFolder) error {
	return r.db.WithContext(ctx).Save(folder).Error
}

func (r *knowledgeFolderRepository) GetByID(ctx context.Context, tenantID uint64, id string) (*types.KnowledgeFolder, error) {
	var folder types.KnowledgeFolder
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		First(&folder).Error; err != nil {
		return nil, err
	}
	return &folder, nil
}

func (r *knowledgeFolderRepository) GetBySeqID(ctx context.Context, tenantID uint64, seqID int64) (*types.KnowledgeFolder, error) {
	var folder types.KnowledgeFolder
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND seq_id = ?", tenantID, seqID).
		First(&folder).Error; err != nil {
		return nil, err
	}
	return &folder, nil
}

func (r *knowledgeFolderRepository) GetByName(ctx context.Context, tenantID uint64, kbID string, parentID string, name string) (*types.KnowledgeFolder, error) {
	var folder types.KnowledgeFolder
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND knowledge_base_id = ? AND parent_id = ? AND name = ?",
			tenantID, kbID, parentID, name).
		First(&folder).Error; err != nil {
		return nil, err
	}
	return &folder, nil
}

func (r *knowledgeFolderRepository) ListByKB(
	ctx context.Context,
	tenantID uint64,
	kbID string,
	page *types.Pagination,
	keyword string,
	parentID *string,
) ([]*types.KnowledgeFolder, int64, error) {
	if page == nil {
		page = &types.Pagination{}
	}
	keyword = strings.TrimSpace(keyword)

	baseQuery := r.db.WithContext(ctx).Model(&types.KnowledgeFolder{}).
		Where("tenant_id = ? AND knowledge_base_id = ?", tenantID, kbID)
	if parentID != nil {
		baseQuery = baseQuery.Where("parent_id = ?", *parentID)
	}
	if keyword != "" {
		escaped := escapeLikeKeyword(keyword)
		baseQuery = baseQuery.Where("name LIKE ?", "%"+escaped+"%")
	}

	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	dataQuery := r.db.WithContext(ctx).
		Where("tenant_id = ? AND knowledge_base_id = ?", tenantID, kbID)
	if parentID != nil {
		dataQuery = dataQuery.Where("parent_id = ?", *parentID)
	}
	if keyword != "" {
		escaped := escapeLikeKeyword(keyword)
		dataQuery = dataQuery.Where("name LIKE ?", "%"+escaped+"%")
	}

	var folders []*types.KnowledgeFolder
	if err := dataQuery.
		Order("depth ASC, sort_order ASC, created_at DESC, seq_id DESC").
		Offset(page.Offset()).
		Limit(page.Limit()).
		Find(&folders).Error; err != nil {
		return nil, 0, err
	}

	return folders, total, nil
}

func (r *knowledgeFolderRepository) ListAllByKB(ctx context.Context, tenantID uint64, kbID string) ([]*types.KnowledgeFolder, error) {
	var folders []*types.KnowledgeFolder
	if err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND knowledge_base_id = ?", tenantID, kbID).
		Order("depth ASC, sort_order ASC, created_at ASC, seq_id ASC").
		Find(&folders).Error; err != nil {
		return nil, err
	}
	return folders, nil
}

type folderCountResult struct {
	FolderID string `gorm:"column:folder_id"`
	Count    int64  `gorm:"column:count"`
}

func (r *knowledgeFolderRepository) BatchCountKnowledge(
	ctx context.Context,
	tenantID uint64,
	kbID string,
	folderIDs []string,
) (map[string]types.KnowledgeFolderReferenceCounts, error) {
	result := make(map[string]types.KnowledgeFolderReferenceCounts, len(folderIDs))
	if len(folderIDs) == 0 {
		return result, nil
	}
	for _, id := range folderIDs {
		result[id] = types.KnowledgeFolderReferenceCounts{}
	}

	var counts []folderCountResult
	if err := r.db.WithContext(ctx).
		Model(&types.Knowledge{}).
		Select("folder_id, COUNT(*) as count").
		Where("tenant_id = ? AND knowledge_base_id = ? AND folder_id IN (?) AND deleted_at IS NULL", tenantID, kbID, folderIDs).
		Group("folder_id").
		Find(&counts).Error; err != nil {
		return nil, err
	}
	for _, row := range counts {
		v := result[row.FolderID]
		v.KnowledgeCount = row.Count
		result[row.FolderID] = v
	}
	return result, nil
}

func (r *knowledgeFolderRepository) HasChildFolders(ctx context.Context, tenantID uint64, kbID string, folderID string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&types.KnowledgeFolder{}).
		Where("tenant_id = ? AND knowledge_base_id = ? AND parent_id = ?", tenantID, kbID, folderID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *knowledgeFolderRepository) Delete(ctx context.Context, tenantID uint64, id string) error {
	return r.db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, id).
		Delete(&types.KnowledgeFolder{}).Error
}
