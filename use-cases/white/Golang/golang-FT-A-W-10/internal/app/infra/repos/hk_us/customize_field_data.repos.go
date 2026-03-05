package hk_us

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"gitlab.futunn.com/esop-golang/dali_common_kms_tool/pkg/crypto"
	"gitlab.futunn.com/esop-golang/middleware"
	"gitlab.futunn.com/esop-golang/report"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/entity"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/enum"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/helper/logger"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/helper/paginator_helper"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/helper/util"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/infra/repos"
	model "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/model/db/hk_us_customize_field"
	"gitlab.futunn.com/infra/frpc/pkg/log"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
)

type CustomizeFieldDataRepos struct {
	*repos.BaseRepos
	ctx       context.Context
	db        *gorm.DB
	noDecrypt bool
	crypt     *crypto.Helper
}

func NewCustomizeFieldDataRepos(ctx context.Context, db *gorm.DB) *CustomizeFieldDataRepos {
	baseRepos := repos.NewBaseRepos(db, ctx)
	helper, err := crypto.GetInstanceByIdentity(ctx, fmt.Sprint(middleware.GetCompanyIdFromCtx(ctx)))
	if err != nil {
		logger.ErrorWithReport(ctx, "NewCustomizeFieldDataRepos err", log.Any("err", err))
	}
	return &CustomizeFieldDataRepos{ctx: ctx, BaseRepos: baseRepos, db: db, noDecrypt: false, crypt: helper}
}

func (r *CustomizeFieldDataRepos) Db(bizType string) *gorm.DB {
	dataModel := r.Model(bizType)
	return r.db.Model(dataModel)
}

func (r *CustomizeFieldDataRepos) Model(bizType string) customize_field_data_interface {
	switch bizType {
	case enum.TYPE_HK_US_EMPLOYEE:
		return &model.EmployeeCustomizeField{}
	case enum.TYPE_HK_US_GRANT:
		return &model.IncentiveCustomizeField{}
	case enum.TYPE_HK_US_GRANT_PENDING:
		return &model.IncentivePendingCustomizeField{}
	case enum.TYPE_HK_US_GRANT_DETAIL:
		return &model.IncentiveDetailCustomizeField{}
	case enum.TYPE_HK_US_REPURCHASE:
		return &model.RepurchaseCustomizeField{}
	default:
		return nil
	}
}

func (r *CustomizeFieldDataRepos) NoDecrypt(noDecrypt bool) {
	r.noDecrypt = noDecrypt
}

func (r *CustomizeFieldDataRepos) GetFieldValues(bizType string, fieldId string) ([]string, error) {
	var result []string
	r.Db(bizType).Scopes(r.OfCompany(r.ctx)).Distinct(fieldId).
		Where(fieldId+" IS NOT null").Where(fieldId+" <> ?", "").
		Pluck(fieldId, &result)
	err := r.crypt.DecryptSlice(r.ctx, result)
	if err != nil {

		logger.ErrorWithReport(r.ctx, "GetFieldValues异常", log.ErrorField(err), log.Any("bizType", bizType), log.Any("fieldId", fieldId))
		return nil, err
	}
	return result, nil
}

func (r *CustomizeFieldDataRepos) GetEmpFieldValue(bizType string, fieldId, fieldName string, pageNum, pageSize uint32) ([]*entity.CustomizeFieldDataEntity, *entity.Paginator, error) {
	var fields []*model.EmployeeCustomizeField
	db := r.db.Model(&model.EmployeeCustomizeField{}).Scopes(r.OfCompany(r.ctx)).Distinct(fieldId).
		Where(fieldId+" IS NOT null").Where(fieldId+" <> ?", "").
		Select([]string{fieldId, "employee_id"})
	pageInfo, err := paginator_helper.Paging(db, pageNum, pageSize, &fields)
	if err != nil {
		report.LogErrorReportWarn(r.ctx, "[GetEmpFieldValue]分页查询报错", err, nil)
		return nil, nil, err
	}
	err = r.crypt.DecryptStructSlice(r.ctx, fields)
	if err != nil {

		logger.ErrorWithReport(r.ctx, "GetFieldValues异常", log.ErrorField(err), log.Any("bizType", bizType), log.Any("fieldId", fieldId))
		return nil, nil, err
	}
	res := make([]*entity.CustomizeFieldDataEntity, 0, len(fields))
	for _, field := range fields {
		v := reflect.ValueOf(*field)
		key := enum.FieldId + fieldId[9:]
		value := v.FieldByName(key)
		res = append(res, &entity.CustomizeFieldDataEntity{
			ForeignId: field.EmployeeId,
			ValueMap:  map[string]string{fieldName: value.String()},
		})
	}
	return res, pageInfo, nil
}

func (r *CustomizeFieldDataRepos) CleanData(settingEntity *entity.CustomizeFieldSettingEntity) error {
	err := r.Db(settingEntity.Type).Scopes(r.OfCompany(r.ctx)).Where(settingEntity.FieldId + " IS NOT null").Updates(map[string]interface{}{settingEntity.FieldId: ""}).Error
	return err
}

func (r *CustomizeFieldDataRepos) GrantActiveBind(grantPendingId int32, grantId int32) error {
	err := r.Db(enum.TYPE_HK_US_GRANT_PENDING).Scopes(r.OfCompany(r.ctx)).
		Where(map[string]interface{}{"grant_pending_id": grantPendingId}).
		Updates(map[string]interface{}{"grant_id": grantId}).Error
	return err
}

func (r *CustomizeFieldDataRepos) SetData(dataEntity *entity.CustomizeFieldDataEntity) error {
	report.Info("SetData repos 进入")
	dataModel := r.Model(dataEntity.Type)
	report.Info("SetData repos dataModel")
	err := r.Db(dataEntity.Type).Scopes(r.OfCompany(r.ctx)).
		Where(map[string]interface{}{dataModel.GetForeignIdKey(): dataEntity.ForeignId}).
		First(dataModel).Error
	report.Info("SetData repos First")
	if errors.Is(err, gorm.ErrRecordNotFound) {
		report.Info("SetData repos ErrRecordNotFound")
		dataModel.SetCompanyId(r.GetCompanyId(r.ctx))
		dataModel.SetForeignId(dataEntity.ForeignId)
		err = r.Db(dataEntity.Type).Create(dataModel).Error
		report.Info("SetData repos Create")
		if err != nil {
			return err
		}
	}
	if err != nil {
		report.Info("SetData repos First err")
		return err
	}
	updates := make(map[string]interface{}, len(dataEntity.ValueMap))
	needCryData := make(map[string]interface{}, 0)
	if !r.noDecrypt {
		for key, value := range dataEntity.ValueMap {
			updates[key] = value
			if len(value) <= 300 {
				needCryData[key] = value
			}
		}
		if len(needCryData) > 0 {
			report.Info("SetData repos encryptFields")
			err = r.crypt.EncryptMap(r.ctx, needCryData)
			report.Info("SetData repos EncryptMap")
		}
		if err != nil {
			return err
		}

		for k, v := range needCryData {
			updates[k] = v
		}
	}
	err = r.Db(dataEntity.Type).Scopes(r.OfCompany(r.ctx)).
		Where(map[string]interface{}{dataModel.GetForeignIdKey(): dataEntity.ForeignId}).
		Updates(updates).Error
	report.Info("SetData repos 完成")
	return err
}

func (r *CustomizeFieldDataRepos) GetData(bizType string, foreignId int32) (*entity.CustomizeFieldDataEntity, error) {
	settingRepos := NewCustomizeFieldSettingRepos(r.ctx, r.db)
	fieldIds, err := settingRepos.GetUsedFieldIds(bizType, true)
	if err != nil {
		return nil, err
	}
	dataModel := r.Model(bizType)
	if len(fieldIds) > 0 {
		err = r.Db(bizType).Scopes(r.OfCompany(r.ctx)).
			Where(map[string]interface{}{dataModel.GetForeignIdKey(): foreignId}).First(dataModel).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	dataEntity := &entity.CustomizeFieldDataEntity{
		Id:        dataModel.GetId(),
		Type:      bizType,
		ForeignId: foreignId,
		ValueMap:  make(map[string]string, len(fieldIds)),
	}
	if !r.noDecrypt {
		err = r.crypt.DecryptStruct(r.ctx, dataModel)
		if err != nil {
			return nil, err
		}
	}
	dataMap, _ := util.ToStringMap(dataModel)
	for _, fieldId := range fieldIds {
		key := "FieldId_" + fieldId[9:]
		dataEntity.ValueMap[fieldId] = dataMap[key]
	}
	return dataEntity, nil
}

func (r *CustomizeFieldDataRepos) DeleteDatas(bizType string, foreignIds []int32) error {
	dataModel := r.Model(bizType)
	return r.Db(bizType).Scopes(r.OfCompany(r.ctx)).
		Where(map[string]interface{}{dataModel.GetForeignIdKey(): foreignIds}).Delete(dataModel).Error
}
func (r *CustomizeFieldDataRepos) GetDatas(bizType string, foreignIds []int32, filterAble bool) ([]*entity.CustomizeFieldDataEntity, error) {
	dataModel := r.Model(bizType)
	var dataModels []customize_field_data_interface
	var err error
	query := r.Db(bizType).Select("*").Scopes(r.OfCompany(r.ctx)).
		Where(map[string]interface{}{dataModel.GetForeignIdKey(): foreignIds})
	if _, ok := dataModel.(*model.EmployeeCustomizeField); ok {
		var impDataModels []*model.EmployeeCustomizeField
		err = query.Find(&impDataModels).Error
		if !r.noDecrypt {
			err = r.crypt.DecryptStructSlice(r.ctx, &impDataModels)
		}
		for _, model := range impDataModels {
			dataModels = append(dataModels, model)
		}
	}
	if _, ok := dataModel.(*model.IncentiveCustomizeField); ok {
		var impDataModels []*model.IncentiveCustomizeField
		err = query.Find(&impDataModels).Error
		if !r.noDecrypt {
			err = r.crypt.DecryptStructSlice(r.ctx, &impDataModels)
		}
		for _, model := range impDataModels {
			dataModels = append(dataModels, model)
		}
	}
	if _, ok := dataModel.(*model.IncentivePendingCustomizeField); ok {
		var impDataModels []*model.IncentivePendingCustomizeField
		err = query.Find(&impDataModels).Error
		if !r.noDecrypt {
			err = r.crypt.DecryptStructSlice(r.ctx, &impDataModels)
		}
		for _, model := range impDataModels {
			dataModels = append(dataModels, model)
		}
	}
	if _, ok := dataModel.(*model.IncentiveDetailCustomizeField); ok {
		var impDataModels []*model.IncentiveDetailCustomizeField
		err = query.Find(&impDataModels).Error
		if !r.noDecrypt {
			err = r.crypt.DecryptStructSlice(r.ctx, &impDataModels)
		}
		for _, model := range impDataModels {
			dataModels = append(dataModels, model)
		}
	}
	if _, ok := dataModel.(*model.RepurchaseCustomizeField); ok {
		var impDataModels []*model.RepurchaseCustomizeField
		err = query.Find(&impDataModels).Error
		if !r.noDecrypt {
			err = r.crypt.DecryptStructSlice(r.ctx, &impDataModels)
		}
		for _, model := range impDataModels {
			dataModels = append(dataModels, model)
		}
	}
	if err != nil {
		return nil, err
	}
	var fieldIds []string
	settingRepos := NewCustomizeFieldSettingRepos(r.ctx, r.db)
	fieldIds, err = settingRepos.GetUsedFieldIds(bizType, filterAble)
	if err != nil {
		return nil, err
	}
	dataEntityList := make([]*entity.CustomizeFieldDataEntity, 0, len(dataModels))
	for _, dataModel := range dataModels {
		dataEntity := &entity.CustomizeFieldDataEntity{
			Id:        dataModel.GetId(),
			Type:      dataModel.GetBizType(),
			ForeignId: dataModel.GetForeignId(),
			ValueMap:  make(map[string]string, len(fieldIds)),
		}
		dataMap, _ := util.ToStringMap(dataModel)
		for _, fieldId := range fieldIds {
			key := "FieldId_" + fieldId[9:]
			dataEntity.ValueMap[fieldId] = dataMap[key]
		}
		dataEntityList = append(dataEntityList, dataEntity)
	}
	return dataEntityList, nil
}
