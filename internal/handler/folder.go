package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	secutils "github.com/Tencent/WeKnora/internal/utils"
	"github.com/gin-gonic/gin"
)

type FolderHandler struct {
	folderService interfaces.KnowledgeFolderService
	folderRepo    interfaces.KnowledgeFolderRepository
}

func NewFolderHandler(
	folderService interfaces.KnowledgeFolderService,
	folderRepo interfaces.KnowledgeFolderRepository,
) *FolderHandler {
	return &FolderHandler{folderService: folderService, folderRepo: folderRepo}
}

func (h *FolderHandler) resolveFolderID(c *gin.Context) (string, error) {
	return h.resolveFolderIDWithCtx(c, c.Request.Context())
}

func (h *FolderHandler) resolveFolderIDWithCtx(c *gin.Context, ctx context.Context) (string, error) {
	folderIDParam := secutils.SanitizeForLog(c.Param("folder_id"))
	if seqID, err := strconv.ParseInt(folderIDParam, 10, 64); err == nil {
		tenantID := types.MustTenantIDFromContext(ctx)
		folder, err := h.folderRepo.GetBySeqID(ctx, tenantID, seqID)
		if err != nil {
			return "", errors.NewNotFoundError("文件夹不存在")
		}
		return folder.ID, nil
	}
	return folderIDParam, nil
}

func (h *FolderHandler) ListFolders(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))

	var page types.Pagination
	if err := c.ShouldBindQuery(&page); err != nil {
		logger.Error(ctx, "Failed to bind pagination query", err)
		c.Error(errors.NewBadRequestError("分页参数不合法").WithDetails(err.Error()))
		return
	}

	keyword := secutils.SanitizeForLog(c.Query("keyword"))
	var parentID *string
	if raw, ok := c.GetQuery("parent_id"); ok {
		val := secutils.SanitizeForLog(raw)
		parentID = &val
	}

	folders, err := h.folderService.ListFolders(ctx, kbID, &page, keyword, parentID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    folders,
	})
}

type createFolderRequest struct {
	Name      string `json:"name" binding:"required"`
	ParentID  string `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
}

func (h *FolderHandler) CreateFolder(c *gin.Context) {
	ctx := c.Request.Context()
	kbID := secutils.SanitizeForLog(c.Param("id"))

	var req createFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to bind create folder payload", err)
		c.Error(errors.NewBadRequestError("请求参数不合法").WithDetails(err.Error()))
		return
	}

	folder, err := h.folderService.CreateFolder(
		ctx,
		kbID,
		secutils.SanitizeForLog(req.ParentID),
		secutils.SanitizeForLog(req.Name),
		req.SortOrder,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    folder,
	})
}

type updateFolderRequest struct {
	Name      *string `json:"name"`
	ParentID  *string `json:"parent_id"`
	SortOrder *int    `json:"sort_order"`
}

func (h *FolderHandler) UpdateFolder(c *gin.Context) {
	ctx := c.Request.Context()
	folderID, err := h.resolveFolderID(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req updateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to bind update folder payload", err)
		c.Error(errors.NewBadRequestError("请求参数不合法").WithDetails(err.Error()))
		return
	}

	folder, err := h.folderService.UpdateFolder(ctx, folderID, req.Name, req.ParentID, req.SortOrder)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    folder,
	})
}

func (h *FolderHandler) DeleteFolder(c *gin.Context) {
	ctx := c.Request.Context()
	folderID, err := h.resolveFolderID(c)
	if err != nil {
		c.Error(err)
		return
	}

	force := c.Query("force") == "true"
	if err := h.folderService.DeleteFolder(ctx, folderID, force); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}
