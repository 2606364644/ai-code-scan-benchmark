package service

import (
	"fmt"

	"github.com/example/golang-rce-2/internal/app/model"
	"github.com/example/golang-rce-2/internal/app/util"
)

type AnalysisStepFunc func(task *model.AnalysisTask) error

type PipelineService struct {
	analysisSvc *AnalysisService
	styleSvc    *StyleService
	reportSvc   *ReportService
}

func NewPipelineService(
	analysisSvc *AnalysisService,
	styleSvc *StyleService,
	reportSvc *ReportService,
) *PipelineService {
	return &PipelineService{
		analysisSvc: analysisSvc,
		styleSvc:    styleSvc,
		reportSvc:   reportSvc,
	}
}

func (s *PipelineService) ExecutePipeline(taskID uint, steps []string) error {
	if err := util.ValidatePipelineSteps(steps); err != nil {
		return err
	}

	task, err := s.analysisSvc.GetTask(taskID)
	if err != nil {
		return fmt.Errorf("任务不存在: %w", err)
	}

	stepFuncMap := map[string]AnalysisStepFunc{
		"code_analysis":   s.runCodeAnalysisStep,
		"style_check":     s.runStyleCheckStep,
		"generate_report": s.generateReportStep,
	}

	for _, stepName := range steps {
		stepFn, ok := stepFuncMap[stepName]
		if !ok {
			return fmt.Errorf("未知步骤: %s", stepName)
		}
		if err := stepFn(task); err != nil {
			return fmt.Errorf("步骤 %s 执行失败: %w", stepName, err)
		}
	}
	return nil
}

func (s *PipelineService) runCodeAnalysisStep(task *model.AnalysisTask) error {
	_, err := s.analysisSvc.ExecuteTask(task.ID)
	return err
}

func (s *PipelineService) runStyleCheckStep(task *model.AnalysisTask) error {
	_, err := s.styleSvc.RunStyleCheck(task.ID)
	return err
}

func (s *PipelineService) generateReportStep(task *model.AnalysisTask) error {
	req := &model.CreateReportRequest{
		TenantID: task.TenantID,
		TaskID:   task.ID,
		Format:   model.ReportFormatJSON,
	}
	_, err := s.reportSvc.GenerateReport(req)
	return err
}

func (s *PipelineService) GetPipelineSteps() []string {
	return []string{"code_analysis", "style_check", "generate_report"}
}
