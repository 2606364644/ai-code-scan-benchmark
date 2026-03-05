package service

import (
	"fmt"
	"reflect"

	"github.com/example/golang-rce-5/internal/app/model"
	"github.com/example/golang-rce-5/internal/app/util"
)

type ProcessorService struct {
	archiveSvc    *ArchiveService
	versionSvc    *VersionService
	permissionSvc *PermissionService
}

func NewProcessorService(
	archiveSvc *ArchiveService,
	versionSvc *VersionService,
	permissionSvc *PermissionService,
) *ProcessorService {
	return &ProcessorService{
		archiveSvc:    archiveSvc,
		versionSvc:    versionSvc,
		permissionSvc: permissionSvc,
	}
}

func (s *ProcessorService) Process(req *model.ProcessDocumentRequest) error {
	if err := util.ValidateProcessDocumentRequest(req.TenantID, req.Operation, req.DocumentID); err != nil {
		return err
	}

	methodName, ok := model.OperationMethodMap[req.Operation]
	if !ok {
		return fmt.Errorf("未找到操作 %s 对应的方法", req.Operation)
	}

	method := reflect.ValueOf(s).MethodByName(methodName)
	if !method.IsValid() {
		return fmt.Errorf("方法 %s 不存在", methodName)
	}

	results := method.Call([]reflect.Value{reflect.ValueOf(req.DocumentID)})
	if len(results) > 0 && !results[0].IsNil() {
		return results[0].Interface().(error)
	}
	return nil
}

func (s *ProcessorService) ExecuteArchive(jobID uint) error {
	_, err := s.archiveSvc.ExecuteJob(jobID)
	return err
}

func (s *ProcessorService) CreateVersion(documentID uint) error {
	_, err := s.versionSvc.CreateVersion(documentID)
	return err
}
