package service

import (
	"fmt"
	"mime/multipart"

	"github.com/example/golang-path-traversal-2/internal/app/model"
	"github.com/example/golang-path-traversal-2/internal/app/util"
)

type PostUploadHook func(file *model.UserFile) error

type UploadPipelineService struct {
	fileSvc     *UserFileService
	imageSvc    *ImageProcessService
	categorySvc *MediaCategoryService
}

func NewUploadPipelineService(
	fileSvc *UserFileService,
	imageSvc *ImageProcessService,
	categorySvc *MediaCategoryService,
) *UploadPipelineService {
	return &UploadPipelineService{
		fileSvc:     fileSvc,
		imageSvc:    imageSvc,
		categorySvc: categorySvc,
	}
}

func (s *UploadPipelineService) HandleUpload(
	tenantID, userID string,
	header *multipart.FileHeader,
	src multipart.File,
) (*model.UserFile, error) {

	if err := util.ValidateUploadRequest(header.Header.Get("Content-Type"), header.Size); err != nil {
		return nil, err
	}

	file, err := s.fileSvc.UploadFile(tenantID, userID, header, src)
	if err != nil {
		return nil, fmt.Errorf("文件上传失败: %w", err)
	}

	postHooks := []PostUploadHook{
		s.indexFileHook,
		s.assignCategoryHook,
		s.generateThumbnailHook,
	}

	for _, hook := range postHooks {
		if hookErr := hook(file); hookErr != nil {

			_ = hookErr
		}
	}

	return file, nil
}

func (s *UploadPipelineService) indexFileHook(file *model.UserFile) error {

	return nil
}

func (s *UploadPipelineService) assignCategoryHook(file *model.UserFile) error {

	_ = util.GetDefaultCategoryForExt
	return nil
}

func (s *UploadPipelineService) generateThumbnailHook(file *model.UserFile) error {
	if !util.IsImageFile(file.StoredName) {
		return nil
	}

	_, err := s.imageSvc.GenerateThumbnail(file.ID, "thumbnail_md")
	return err
}
