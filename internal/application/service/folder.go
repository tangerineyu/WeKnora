package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	werrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type knowledgeFolderService struct {
	kbService      interfaces.KnowledgeBaseService
	repo           interfaces.KnowledgeFolderRepository
	knowledgeRepo  interfaces.KnowledgeRepository
	kbShareService interfaces.KBShareService
}

// NewKnowledgeFolderService creates a new folder service.
func NewKnowledgeFolderService(
	kbService interfaces.KnowledgeBaseService,
	repo interfaces.KnowledgeFolderRepository,
	knowledgeRepo interfaces.KnowledgeRepository,
	kbShareService interfaces.KBShareService,
) (interfaces.KnowledgeFolderService, error) {
	return &knowledgeFolderService{
		kbService:      kbService,
		repo:           repo,
		knowledgeRepo:  knowledgeRepo,
		kbShareService: kbShareService,
	}, nil
}

func (s *knowledgeFolderService) ListFolders(
	ctx context.Context,
	kbID string,
	page *types.Pagination,
	keyword string,
	parentID *string,
) (*types.PageResult, error) {
	if kbID == "" {
		return nil, werrors.NewBadRequestError("知识库ID不能为空")
	}
	if page == nil {
		page = &types.Pagination{}
	}

	kb, err := s.kbService.GetKnowledgeBaseByID(ctx, kbID)
	if err != nil {
		return nil, err
	}
	tenantID := types.MustTenantIDFromContext(ctx)
	if kb.TenantID != tenantID {
		callerTenantRole := types.TenantRoleFromContext(ctx)
		hasPermission, err := s.kbShareService.HasTenantKBPermission(ctx, kbID, tenantID, callerTenantRole, types.OrgRoleViewer)
		if err != nil || !hasPermission {
			return nil, werrors.NewForbiddenError("无权访问该知识库")
		}
	}

	folders, total, err := s.repo.ListByKB(ctx, kb.TenantID, kbID, page, strings.TrimSpace(keyword), parentID)
	if err != nil {
		return nil, err
	}
	if len(folders) == 0 {
		return types.NewPageResult(total, page, []*types.KnowledgeFolderWithStats{}), nil
	}

	folderIDs := make([]string, 0, len(folders))
	for _, folder := range folders {
		if folder != nil {
			folderIDs = append(folderIDs, folder.ID)
		}
	}

	countsMap, err := s.repo.BatchCountKnowledge(ctx, kb.TenantID, kbID, folderIDs)
	if err != nil {
		return nil, err
	}

	results := make([]*types.KnowledgeFolderWithStats, 0, len(folders))
	for _, folder := range folders {
		if folder == nil {
			continue
		}
		hasChildren, err := s.repo.HasChildFolders(ctx, kb.TenantID, kbID, folder.ID)
		if err != nil {
			return nil, err
		}
		results = append(results, &types.KnowledgeFolderWithStats{
			KnowledgeFolder: *folder,
			KnowledgeCount:  countsMap[folder.ID].KnowledgeCount,
			HasChildren:     hasChildren,
		})
	}

	return types.NewPageResult(total, page, results), nil
}

func (s *knowledgeFolderService) CreateFolder(
	ctx context.Context,
	kbID string,
	parentID string,
	name string,
	sortOrder int,
) (*types.KnowledgeFolder, error) {
	name = types.CleanKnowledgeFolderName(name)
	if kbID == "" || name == "" {
		return nil, werrors.NewBadRequestError("知识库ID和文件夹名称不能为空")
	}
	kb, err := s.kbService.GetKnowledgeBaseByID(ctx, kbID)
	if err != nil {
		return nil, err
	}
	if kb.Type != types.KnowledgeBaseTypeDocument {
		return nil, werrors.NewBadRequestError("仅文档知识库支持文件夹")
	}

	parentID = strings.TrimSpace(parentID)
	parentPath := ""
	depth := 1
	if parentID != types.KnowledgeFolderRootID {
		parent, err := s.repo.GetByID(ctx, kb.TenantID, parentID)
		if err != nil {
			return nil, err
		}
		if parent.KnowledgeBaseID != kbID {
			return nil, werrors.NewBadRequestError("父文件夹不属于当前知识库")
		}
		parentPath = parent.Path
		depth = parent.Depth + 1
	}

	existing, err := s.repo.GetByName(ctx, kb.TenantID, kbID, parentID, name)
	if err == nil && existing != nil {
		return nil, werrors.NewConflictError("同级文件夹名称已存在")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	now := time.Now()
	path := name
	if parentPath != "" {
		path = parentPath + "/" + name
	}
	folder := &types.KnowledgeFolder{
		ID:              uuid.New().String(),
		TenantID:        kb.TenantID,
		KnowledgeBaseID: kbID,
		ParentID:        parentID,
		Name:            name,
		Path:            path,
		Depth:           depth,
		SortOrder:       sortOrder,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.Create(ctx, folder); err != nil {
		return nil, err
	}
	return folder, nil
}

func (s *knowledgeFolderService) GetFolderByID(ctx context.Context, id string) (*types.KnowledgeFolder, error) {
	if id == "" {
		return nil, werrors.NewBadRequestError("文件夹ID不能为空")
	}
	tenantID := types.MustTenantIDFromContext(ctx)
	return s.repo.GetByID(ctx, tenantID, id)
}

func (s *knowledgeFolderService) UpdateFolder(
	ctx context.Context,
	id string,
	name *string,
	parentID *string,
	sortOrder *int,
) (*types.KnowledgeFolder, error) {
	if id == "" {
		return nil, werrors.NewBadRequestError("文件夹ID不能为空")
	}
	tenantID := types.MustTenantIDFromContext(ctx)
	folder, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	newName := folder.Name
	if name != nil {
		newName = types.CleanKnowledgeFolderName(*name)
		if newName == "" {
			return nil, werrors.NewBadRequestError("文件夹名称不能为空")
		}
	}

	targetParentID := folder.ParentID
	if parentID != nil {
		targetParentID = strings.TrimSpace(*parentID)
	}

	parentPath := ""
	depth := 1
	if targetParentID != types.KnowledgeFolderRootID {
		if targetParentID == folder.ID {
			return nil, werrors.NewBadRequestError("不能将文件夹移动到自身下")
		}
		parent, err := s.repo.GetByID(ctx, tenantID, targetParentID)
		if err != nil {
			return nil, err
		}
		if parent.KnowledgeBaseID != folder.KnowledgeBaseID {
			return nil, werrors.NewBadRequestError("父文件夹不属于当前知识库")
		}
		if parent.Path == folder.Path || strings.HasPrefix(parent.Path, folder.Path+"/") {
			return nil, werrors.NewBadRequestError("不能将文件夹移动到自身或子文件夹下")
		}
		parentPath = parent.Path
		depth = parent.Depth + 1
	}

	existing, err := s.repo.GetByName(ctx, tenantID, folder.KnowledgeBaseID, targetParentID, newName)
	if err == nil && existing != nil && existing.ID != folder.ID {
		return nil, werrors.NewConflictError("同级文件夹名称已存在")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	allFolders, err := s.repo.ListAllByKB(ctx, tenantID, folder.KnowledgeBaseID)
	if err != nil {
		return nil, err
	}
	oldPath := folder.Path
	newPath := newName
	if parentPath != "" {
		newPath = parentPath + "/" + newName
	}
	now := time.Now()

	for _, item := range allFolders {
		switch {
		case item.ID == folder.ID:
			item.ParentID = targetParentID
			item.Name = newName
			item.Path = newPath
			item.Depth = depth
		case strings.HasPrefix(item.Path, oldPath+"/"):
			item.Path = newPath + item.Path[len(oldPath):]
			item.Depth = len(strings.Split(item.Path, "/"))
		default:
			continue
		}
		if sortOrder != nil && item.ID == folder.ID {
			item.SortOrder = *sortOrder
		}
		item.UpdatedAt = now
		if err := s.repo.Update(ctx, item); err != nil {
			return nil, err
		}
		if item.ID == folder.ID {
			folder = item
		}
	}

	return folder, nil
}

func (s *knowledgeFolderService) DeleteFolder(ctx context.Context, id string, force bool) error {
	if id == "" {
		return werrors.NewBadRequestError("文件夹ID不能为空")
	}
	tenantID := types.MustTenantIDFromContext(ctx)
	folder, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	hasChildren, err := s.repo.HasChildFolders(ctx, tenantID, folder.KnowledgeBaseID, folder.ID)
	if err != nil {
		return err
	}
	if hasChildren {
		return werrors.NewBadRequestError("文件夹下仍有子文件夹")
	}
	knowledgeCount, err := s.knowledgeRepo.CountByFolderID(ctx, tenantID, folder.KnowledgeBaseID, folder.ID)
	if err != nil {
		return err
	}
	if knowledgeCount > 0 && !force {
		return werrors.NewConflictError(fmt.Sprintf("文件夹下仍有 %d 个文档", knowledgeCount))
	}
	if knowledgeCount > 0 {
		if err := s.knowledgeRepo.ClearKnowledgeFolderByFolderID(ctx, tenantID, folder.KnowledgeBaseID, folder.ID); err != nil {
			return err
		}
	}
	return s.repo.Delete(ctx, tenantID, id)
}
