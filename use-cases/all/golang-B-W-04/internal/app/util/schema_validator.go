package util

import (
	"fmt"
	"strings"

	"github.com/example/golang-rce-4/internal/app/model"
)

func ValidateCreateAnalysisRequest(tenantID, projectName, language, sourceDir string) error {
	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("tenant_id 不能为空")
	}
	if err := ValidateProjectName(projectName); err != nil {
		return err
	}
	if err := ValidateLanguage(language); err != nil {
		return err
	}
	if err := ValidateSourceDir(sourceDir); err != nil {
		return err
	}
	return nil
}

func ValidatePipelineSteps(steps []string) error {
	if len(steps) == 0 {
		return fmt.Errorf("流水线步骤不能为空")
	}
	for _, step := range steps {
		if !model.AllowedPipelineSteps[step] {
			return fmt.Errorf("不支持的流水线步骤: %s", step)
		}
	}
	return nil
}

func ValidateReportFormat(format string) error {
	if !model.AllowedReportFormats[strings.ToLower(format)] {
		return fmt.Errorf("不支持的报告格式: %s，允许值: html, json, pdf", format)
	}
	return nil
}
