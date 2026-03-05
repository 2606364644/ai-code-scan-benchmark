package customize_field

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	custom_validator "gitlab.futunn.com/esop-golang/custom-validator"
	"gitlab.futunn.com/esop-golang/report"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/entity"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/enum"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/errors"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/helper/logger"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/helper/util"
	"gitlab.futunn.com/infra/frpc/pkg/log"
)

type DataLogic struct {
	ctx          context.Context
	settingRepos SettingReposInterface
	dataRepos    DataReposInterface
}

func NewDataLogic(ctx context.Context, settingRepos SettingReposInterface, dataRepos DataReposInterface) *DataLogic {
	return &DataLogic{ctx: ctx, settingRepos: settingRepos, dataRepos: dataRepos}
}

func (l *DataLogic) CheckSetData(dataEntity *entity.CustomizeFieldDataEntity) (int32, string, []string, error) {
	result := 0
	message := ""
	fields := make([]string, 0)
	settingEntitys, err := l.settingRepos.ListAbleCache(dataEntity.Type)
	if err != nil {
		return int32(result), message, fields, errors.NewErrTypeSystem(err.Error())
	}
	for field, value := range dataEntity.ValueMap {
		exits := false
		for _, settingEntity := range settingEntitys {
			if field != settingEntity.FieldId {
				continue
			}
			exits = true
			if value == "" {
				break
			}
			if settingEntity.IsTxtType() {

				if err := custom_validator.SafeString(l.ctx, value); err != nil {
					result = 1
					message += util.Trans(l.ctx, "err", "【%s】中存在特殊字符或连续空格", settingEntity.FieldName) + ";"
				}
				if utf8.RuneCountInString(value) > 1000 {
					message += util.Trans(l.ctx, "err", "【%s】超出最大长度1000字符", settingEntity.FieldName) + ";"
				}
			}
			if settingEntity.IsSingleType() {
				exitsEnum := false
				for _, e := range settingEntity.Enums {
					if value == e {
						exitsEnum = true
					}
				}
				if !exitsEnum {
					result = 1
					message += util.Trans(l.ctx, "err", "【%s】需录入已添加的选项", settingEntity.FieldName) + ";"
					fields = append(fields, field)
				}
			}
			if settingEntity.IsNumType() {
				if len(value) > 300 {
					message += util.Trans(l.ctx, "err", "【%s】超出最大长度300字符", settingEntity.FieldName) + ";"
				}

				reg, _ := regexp.Compile(`^-?\d+(\.\d+)?$`)
				if !reg.MatchString(value) {
					result = 1
					message += util.Trans(l.ctx, "err", "【%s】必须是数值", settingEntity.FieldName) + ";"
				}
			}
			if settingEntity.IsDateType() {
				_, err1 := custom_validator.ExcelDateToTime(value)
				if err1 != nil {
					result = 1
					message += util.Trans(l.ctx, "err", "【%s】必须是日期", settingEntity.FieldName) + ";"
				}
			}
		}
		if !exits {
			result = 1
			message += fmt.Sprintf("【%s】未配置自定义字段；", field) + ";"
			fields = append(fields, field)
		}
	}
	if len(message) > 0 {
		result = 1
	}
	return int32(result), strings.Trim(message, ";"), fields, nil
}
func (l *DataLogic) SetData(entity *entity.CustomizeFieldDataEntity) error {
	report.Info("SetData logic 进入")
	result, message, _, err := l.CheckSetData(entity)
	report.Info("SetData logic 校验完毕")
	if err != nil {
		report.Info("SetData logic 校验错误")
		return err
	}
	if result != 0 {
		report.Info("SetData logic 校验失败")
		return errors.NewErrTypeUserNoTrans(message)
	}
	settingEntitys, _ := l.settingRepos.ListAbleCache(entity.Type)
	for _, settingEntity := range settingEntitys {
		if settingEntity.IsDateType() {

			if v, ok := entity.ValueMap[settingEntity.FieldId]; ok && len(v) != 0 {
				t, _ := custom_validator.ExcelDateToTime(v)
				entity.ValueMap[settingEntity.FieldId] = t.Format(enum.CommonTimeLayoutYmd)
			}
		}
	}
	err = l.dataRepos.SetData(entity)
	report.Info("SetData logic 仓储完成")
	if err != nil {
		return errors.NewErrTypeSystem(err.Error())
	}
	return nil
}

func (l *DataLogic) DeleteDatas(cusType string, foreignIds []int32) error {
	return l.dataRepos.DeleteDatas(cusType, foreignIds)
}

func (l *DataLogic) GetData(bizType string, foreignId int32) (*entity.CustomizeFieldDataEntity, error) {
	report.Info("获取自定义字段数据")
	logger.Info(l.ctx, "获取自定义字段数据进入", log.Any("bizType", bizType), log.Any("foreignId", foreignId))
	dataEntity, err := l.dataRepos.GetData(bizType, foreignId)
	if err != nil {
		report.Warn("获取自定义字段内容异常")
		logger.Error(l.ctx, "获取自定义字段内容异常", log.ErrorField(err))
		return nil, errors.NewErrTypeSystem(err.Error())
	}
	report.LogInfo(l.ctx, "获取自定义字段内容成功", report.LogData{
		"bizType":   bizType,
		"foreignId": foreignId,
		"data":      *dataEntity,
	})
	return dataEntity, nil
}

func (l *DataLogic) GetDatas(bizType string, foreignIds []int32) ([]*entity.CustomizeFieldDataEntity, error) {
	report.Info("获取自定义字段数据s")
	logger.Info(l.ctx, "获取自定义字段数据s进入", log.Any("bizType", bizType), log.Any("foreignIds", foreignIds))
	settings, err1 := l.settingRepos.ListAble(bizType)
	if err1 != nil {
		report.Warn("获取自定义字段设置异常")
		logger.Error(l.ctx, "获取自定义字段设置异常", log.ErrorField(err1))
		return nil, err1
	}
	if len(settings) == 0 {
		return nil, nil
	}
	dataEntitys, err := l.dataRepos.GetDatas(bizType, foreignIds, true)
	if err != nil {
		report.Warn("获取自定义字段内容s异常")
		logger.Error(l.ctx, "获取自定义字段内容s异常", log.ErrorField(err))
		return nil, errors.NewErrTypeSystem(err.Error())
	}
	dataEntityMap := make(map[int32]*entity.CustomizeFieldDataEntity, len(foreignIds))
	for _, dataEntity := range dataEntitys {
		dataEntityMap[dataEntity.ForeignId] = dataEntity
	}
	result := make([]*entity.CustomizeFieldDataEntity, 0, len(foreignIds))
	for _, foreignId := range foreignIds {
		if dataEntity, ok := dataEntityMap[foreignId]; ok {
			result = append(result, dataEntity)
		} else {
			emptyMap := make(map[string]string, len(settings))
			for _, setting := range settings {
				emptyMap[setting.FieldId] = ""
			}
			result = append(result, &entity.CustomizeFieldDataEntity{
				Id:        0,
				Type:      enum.FIELD_TYPE_TXT,
				ForeignId: foreignId,
				ValueMap:  emptyMap,
			})
		}
	}
	return result, nil
}

func (l *DataLogic) GetAllDatas(bizType string, foreignIds []int32) ([]*entity.CustomizeFieldDataEntity, error) {
	report.Info("获取自定义字段数据s")
	logger.Info(l.ctx, "获取自定义字段数据s进入", log.Any("bizType", bizType), log.Any("foreignIds", foreignIds))
	settings, err1 := l.settingRepos.ListAll(bizType)
	if err1 != nil {
		report.Warn("获取自定义字段设置异常")
		logger.Error(l.ctx, "获取自定义字段设置异常", log.ErrorField(err1))
		return nil, err1
	}
	if len(settings) == 0 {
		return nil, nil
	}
	dataEntitys, err := l.dataRepos.GetDatas(bizType, foreignIds, false)
	if err != nil {
		report.Warn("获取自定义字段内容s异常")
		logger.Error(l.ctx, "获取自定义字段内容s异常", log.ErrorField(err))
		return nil, errors.NewErrTypeSystem(err.Error())
	}
	dataEntityMap := make(map[int32]*entity.CustomizeFieldDataEntity, len(foreignIds))
	for _, dataEntity := range dataEntitys {
		dataEntityMap[dataEntity.ForeignId] = dataEntity
	}
	result := make([]*entity.CustomizeFieldDataEntity, 0, len(foreignIds))
	for _, foreignId := range foreignIds {
		if dataEntity, ok := dataEntityMap[foreignId]; ok {
			result = append(result, dataEntity)
		} else {
			emptyMap := make(map[string]string, len(settings))
			for _, setting := range settings {
				emptyMap[setting.FieldId] = ""
			}
			result = append(result, &entity.CustomizeFieldDataEntity{
				Id:        0,
				Type:      enum.FIELD_TYPE_TXT,
				ForeignId: foreignId,
				ValueMap:  emptyMap,
			})
		}
	}
	return result, nil
}

func (l *DataLogic) GetFieldValues(settingEntity *entity.CustomizeFieldSettingEntity) ([]string, error) {
	return l.dataRepos.GetFieldValues(settingEntity.Type, settingEntity.FieldId)
}

func (l *DataLogic) GetEmpFieldValue(settingEntity *entity.CustomizeFieldSettingEntity, pageNum, pageSize uint32) ([]*entity.CustomizeFieldDataEntity, *entity.Paginator, error) {
	return l.dataRepos.GetEmpFieldValue(settingEntity.Type, settingEntity.FieldId, settingEntity.FieldName, pageNum, pageSize)
}
