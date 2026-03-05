package service

import (
	"fmt"
	"reflect"

	"github.com/example/golang-path-traversal-3/internal/app/model"
	"github.com/example/golang-path-traversal-3/internal/app/util"
)

type AuditProcessorService struct {
	exportSvc  *LogExportService
	reportSvc  *AuditReportService
}

func NewAuditProcessorService(
	exportSvc *LogExportService,
	reportSvc *AuditReportService,
) *AuditProcessorService {
	return &AuditProcessorService{
		exportSvc: exportSvc,
		reportSvc: reportSvc,
	}
}

func (s *AuditProcessorService) RunOperation(req *model.AuditOperationRequest) (interface{}, error) {

	if err := util.ValidateAuditOperationRequest(req.TenantID, req.Operation, req.JobID); err != nil {
		return nil, err
	}

	methodName, ok := model.AuditOperationMap[req.Operation]
	if !ok {
		return nil, fmt.Errorf("操作类型映射不存在: %s", req.Operation)
	}

	method := reflect.ValueOf(s).MethodByName(methodName)
	if !method.IsValid() {
		return nil, fmt.Errorf("操作方法不存在: %s", methodName)
	}

	results := method.Call([]reflect.Value{reflect.ValueOf(req.JobID)})
	if len(results) == 2 {
		if errVal := results[1].Interface(); errVal != nil {
			return nil, errVal.(error)
		}
		return results[0].Interface(), nil
	}
	return nil, fmt.Errorf("操作方法返回值异常")
}

func (s *AuditProcessorService) ProcessExport(jobID uint) (interface{}, error) {
	job, err := s.exportSvc.ExecuteExport(jobID)
	if err != nil {
		return nil, fmt.Errorf("导出执行失败: %w", err)
	}
	return job, nil
}

func (s *AuditProcessorService) ProcessSummarize(jobID uint) (interface{}, error) {
	job, err := s.exportSvc.GetExportJob(jobID)
	if err != nil {
		return nil, fmt.Errorf("获取导出任务失败: %w", err)
	}

	violations := util.CheckExportJobCompliance(job)
	summary := util.BuildReportSummary(job)
	complianceNote := util.FormatComplianceReport(violations)

	return map[string]interface{}{
		"job":        job,
		"summary":    summary,
		"compliance": complianceNote,
		"level":      util.GetComplianceLevel(violations),
	}, nil
}
