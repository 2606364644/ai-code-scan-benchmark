package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/repository"
	"github.com/example/golang-path-traversal-2/internal/app/util"
)

type UserFileService struct {
	repo *repository.UserFileRepository
}

func NewUserFileService(repo *repository.UserFileRepository) *UserFileService {
	return &UserFileService{repo: repo}
}

func (s *UserFileService) UploadFile(tenantID, userID string, header *multipart.FileHeader, src multipart.File) (*model.UserFile, error) {
	if header.Size > model.MaxUploadSize {
		return nil, fmt.Errorf("文件大小超过限制 %d 字节", model.MaxUploadSize)
	}

	cleanName, err := util.ValidateUploadFileName(header.Filename)
	if err != nil {
		return nil, err
	}

	storedName := fmt.Sprintf("%s_%s", util.SanitizeTenantID(tenantID), cleanName)
	storedPath := util.BuildStoredPath(tenantID, userID, storedName)

	if err := os.MkdirAll(filepath.Dir(storedPath), 0755); err != nil {
		return nil, fmt.Errorf("创建存储目录失败: %w", err)
	}

	dst, err := os.Create(storedPath)
	if err != nil {
		return nil, fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, io.LimitReader(src, model.MaxUploadSize+1))
	if err != nil {
		return nil, fmt.Errorf("写入文件失败: %w", err)
	}
	if written > model.MaxUploadSize {
		os.Remove(storedPath)
		return nil, fmt.Errorf("文件大小超过限制")
	}

	userFile := &model.UserFile{
		TenantID:     util.SanitizeTenantID(tenantID),
		UserID:       util.SanitizeUserID(userID),
		OriginalName: header.Filename,
		StoredName:   storedName,
		StoredPath:   storedPath,
		FileSize:     written,
		ContentType:  util.GetContentType(cleanName),
		Status:       model.FileStatusActive,
	}

	if err := s.repo.Create(userFile); err != nil {
		os.Remove(storedPath)
		return nil, fmt.Errorf("保存文件记录失败: %w", err)
	}
	return userFile, nil
}

func (s *UserFileService) PreviewFile(req *model.PreviewRequest) (string, string, error) {
	f, err := s.repo.FindByID(req.FileID)
	if err != nil {
		return "", "", fmt.Errorf("文件不存在: %w", err)
	}

	if f.Status == model.FileStatusDeleted {
		return "", "", fmt.Errorf("文件已删除")
	}

	cleanName, err := util.ValidateUploadFileName(f.StoredName)
	if err != nil {
		return "", "", fmt.Errorf("文件名校验失败: %w", err)
	}

	storedPath := util.BuildStoredPath(util.SanitizeTenantID(req.TenantID), util.SanitizeUserID(req.UserID), cleanName)

	if _, statErr := os.Stat(storedPath); os.IsNotExist(statErr) {
		return "", "", fmt.Errorf("文件不存在于存储中")
	}

	return storedPath, f.ContentType, nil
}

func (s *UserFileService) GetFile(id uint) (*model.UserFile, error) {
	return s.repo.FindByID(id)
}

func (s *UserFileService) ListFiles(tenantID, userID string, limit, offset int) ([]model.UserFile, error) {
	return s.repo.FindByTenantAndUser(tenantID, userID, limit, offset)
}

func (s *UserFileService) DeleteFile(id uint) error {
	f, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	os.Remove(f.StoredPath)
	return nil
}

func (s *UserFileService) GetStorageUsage(tenantID string) (int64, error) {
	return s.repo.SumSizeByTenantID(tenantID)
}
