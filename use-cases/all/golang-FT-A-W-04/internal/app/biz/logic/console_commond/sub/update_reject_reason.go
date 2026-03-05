package sub

import (
	"context"
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"gitlab.futunn.com/infra/frpc/pkg/env"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	commands "gitlab.futunn.com/web-canada-team/services/ca_open_account_service/internal/app/biz/logic/console_commond"
)

const (
	BackupTableName   = "rejection_reason_backup"
	UpdateTableName   = "rejection_reason_update"
	OriginalTableName = "rejection_reason"
)

type UpdateRejectReasonTool struct {
	ctx    context.Context
	db     *gorm.DB
	dryRun bool

	deleteCount         int
	updateCount         int
	addCount            int
	sortOrCategoryCount int
	totalCount          int
	sort                uint32
}

func init() {
	var (
		file   string
		dryRun bool
	)

	updateRejectReasonCmd := &cobra.Command{
		Use:   "updateRejectReason",
		Short: "根据指定表格更新rejectReason信息",
		Long:  `根据指定表格更新rejectReason信息`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateRejectReason(cmd.Context(), file, dryRun)
		},
	}
	commands.AddSubCmd(updateRejectReasonCmd)
	updateRejectReasonCmd.PersistentFlags().StringVar(&file, "file", "./locale/reject_reason_all.xlsx", "文件路径")
	updateRejectReasonCmd.PersistentFlags().BoolVar(&dryRun, "dry_run", true, "是否dry run")
}

func updateRejectReason(ctx context.Context, file string, dryRun bool) error {
	tool, err := NewUpdateRejectReasonTool(ctx, dryRun)
	if err != nil {
		return fmt.Errorf("创建服务失败: %w", err)
	}

	return tool.ProcessFile(file)
}

func (s *UpdateRejectReasonTool) ProcessFile(filePath string) error {
	log.Printf("开始处理文件: %s", filePath)

	if env.IsDevEnv() || env.IsTestEnv() {
		log.Printf("测试环境才有权限创建表，正式环境先手动备份")
		if err := s.setupTables(); err != nil {
			return fmt.Errorf("设置表失败: %w", err)
		}
	}

	if !s.dryRun {
		if !s.confirmNonDryRun() {
			log.Printf("用户取消操作，退出")
			return nil
		}
	}

	data, err := s.readExcelFile(filePath)
	if err != nil {
		return fmt.Errorf("读取Excel文件失败: %w", err)
	}
	log.Printf("Excel文件信息: 共 %d 行数据", len(data))
	log.Printf("Excel文件信息: 处理过后的数据：")
	log.Printf("%v", data)

	for i, row := range data {
		if err := s.processLine(row); err != nil {
			log.Printf("🚨 处理第%d行失败: %v", i+1, err)
		}
	}

	s.printSummary()
	return nil
}

func (s *UpdateRejectReasonTool) setupTables() error {

	if err := s.createTableIfNotExists(BackupTableName); err != nil {
		return err
	}
	if err := s.copyTableData(OriginalTableName, BackupTableName); err != nil {
		return err
	}

	if s.dryRun {
		log.Printf("dry run 模式，将在测试表中操作")
		if err := s.createTableIfNotExists(UpdateTableName); err != nil {
			return err
		}
		if err := s.copyTableData(OriginalTableName, UpdateTableName); err != nil {
			return err
		}
	} else {
		log.Printf("非dry run 模式，将直接在原始表中操作")
	}

	return nil
}

func (s *UpdateRejectReasonTool) createTableIfNotExists(tableName string) error {
	var count int64
	if err := s.db.Raw("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
		tableName).Scan(&count).Error; err != nil {
		return fmt.Errorf("检查表失败: %w", err)
	}

	if count == 0 {
		log.Printf("创建表: %s", tableName)
		if err := s.db.Exec("CREATE TABLE " + tableName + " LIKE " + OriginalTableName).Error; err != nil {
			return fmt.Errorf("创建表失败: %w", err)
		}
	}
	return nil
}
