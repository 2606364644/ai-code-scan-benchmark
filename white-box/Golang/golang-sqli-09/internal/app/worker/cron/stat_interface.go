package cron

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	"gitlab.futunn.com/institution/test_tool_svr/internal/app/helper/excel"
	"gitlab.futunn.com/institution/test_tool_svr/internal/app/model/db/ins_test_tool"
)

type StatInterface struct {
}

type ItfStatData struct {
	Total     int64
	Success   int64
	Fail      int64
	TotalTime decimal.Decimal
	AvgTime   decimal.Decimal
}

func TableName(month string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Table("system_access_log_" + month)
	}
}

func (c *StatInterface) Run(ctx context.Context) error {
	db, _ := gorm.NewDB(ctx, "ins_test_tool")
	month := time.Now().Format("200601")
	//tableName := fmt.Sprintf("system_access_log_%s", month)

	var list []*ins_test_tool.SystemAccessLog
	if err := db.Scopes(TableName(month)).Find(&list).Error; err != nil {
		return err
	}
	sheetName := fmt.Sprintf("工具使用统计_%s", month)
	file, err := excel.NewExportExcel(sheetName, []string{sheetName})
	if err != nil {
		return err
	}
	header := &[]interface{}{"接口名称", "调用耗时（单位秒）", "调用次数", "调用成功数", "调用失败数", "调用平均耗时（单位秒）"}

	itfMap := make(map[string]ItfStatData)
	for _, item := range list {
		statData, ok := itfMap[item.MethodName]
		if !ok {
			statData = ItfStatData{
				Total:     0,
				Success:   0,
				Fail:      0,
				TotalTime: decimal.Zero,
				AvgTime:   decimal.Zero,
			}
		}
		statData.Total++
		if item.RspResult.Int64 == 0 {
			statData.Success++
		} else {
			statData.Fail++
		}
		statData.TotalTime = statData.TotalTime.Add(item.ElapsedTime.Decimal)
		itfMap[item.MethodName] = statData
	}

	data := make([][]interface{}, 0)
	for name, stat := range itfMap {
		decInt64Value := decimal.NewFromInt(stat.Total)
		totalTime := stat.TotalTime.Div(decimal.NewFromInt(1000))
		stat.AvgTime = totalTime.Div(decInt64Value)

		ss := make([]interface{}, 0)
		ss = append(ss, name)
		ss = append(ss, totalTime.StringFixed(6))
		ss = append(ss, stat.Total)
		ss = append(ss, stat.Success)
		ss = append(ss, stat.Fail)
		ss = append(ss, stat.AvgTime.StringFixed(6))
		data = append(data, ss)
	}

	_ = file.SetSheet(sheetName, header, data)
	return file.SaveFile(sheetName + ".xlsx")
}
