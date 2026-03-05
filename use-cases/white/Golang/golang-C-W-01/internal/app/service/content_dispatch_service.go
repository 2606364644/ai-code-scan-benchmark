package service

import (
	"fmt"

	"github.com/example/golang-path-traversal-1/internal/app/model"
	"github.com/example/golang-path-traversal-1/internal/app/util"
)

type ContentActionFunc func(req *model.ContentActionRequest) (string, string, error)

type ContentDispatchService struct {
	templateSvc *TemplateService
	publishSvc  *PublishService
}

func NewContentDispatchService(
	templateSvc *TemplateService,
	publishSvc *PublishService,
) *ContentDispatchService {
	return &ContentDispatchService{
		templateSvc: templateSvc,
		publishSvc:  publishSvc,
	}
}

func (s *ContentDispatchService) Execute(req *model.ContentActionRequest) (string, string, error) {
	if err := util.ValidateContentAction(req.Action, req.TemplateID); err != nil {
		return "", "", err
	}

	actionMap := map[string]ContentActionFunc{
		"download": s.handleDownload,
		"preview":  s.handlePreview,
		"publish":  s.handlePublish,
	}

	handler, ok := actionMap[req.Action]
	if !ok {
		return "", "", fmt.Errorf("未找到处理器: %s", req.Action)
	}
	return handler(req)
}

func (s *ContentDispatchService) handleDownload(req *model.ContentActionRequest) (string, string, error) {
	downloadReq := &model.DownloadRequest{
		TemplateID: req.TemplateID,
		TenantID:   req.TenantID,
		UserID:     req.UserID,
	}
	filePath, contentType, err := s.templateSvc.DownloadTemplate(downloadReq, "")
	if err != nil {
		return "", "", fmt.Errorf("下载失败: %w", err)
	}
	return filePath, contentType, nil
}

func (s *ContentDispatchService) handlePreview(req *model.ContentActionRequest) (string, string, error) {
	t, err := s.templateSvc.GetTemplate(req.TemplateID)
	if err != nil {
		return "", "", fmt.Errorf("模板不存在: %w", err)
	}

	safePath, err := util.SanitizeAndValidatePath(t.FileName)
	if err != nil {
		return "", "", err
	}
	contentType := util.GetTemplateContentType(t.FileName)
	return safePath, contentType, nil
}

func (s *ContentDispatchService) handlePublish(req *model.ContentActionRequest) (string, string, error) {
	_, err := s.publishSvc.PublishTemplate(req.TemplateID, req.UserID, "1.0")
	if err != nil {
		return "", "", fmt.Errorf("发布失败: %w", err)
	}
	return "", "", nil
}
