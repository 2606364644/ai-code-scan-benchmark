package repos

import (
	"context"
	error2 "errors"

	"github.com/shopspring/decimal"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/enum"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/model/db/web_esop2"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
)

type IncentiveIsoNsoDataRepos interface {
	SetDbConn(db *gorm.DB) IncentiveIsoNsoDataRepos
	FindByCondition(ctx context.Context, conditions map[string]interface{}, columns []string) ([]*web_esop2.IncentiveIsoNsoData, error)
	CountByCondition(ctx context.Context, conditions map[string]interface{}) (int64, error)
	GetOptionType(ctx context.Context, conditions map[string]interface{}) (map[uint32]string, error)
	Create(ctx context.Context, mod *web_esop2.IncentiveIsoNsoData) error
	Update(ctx context.Context, id int32, updateInfo map[string]interface{}) error
	Delete(ctx context.Context, employeeId int32, conditions map[string]interface{}) error
}

type IncentiveIsoNsoDataReposImpl struct {
	BaseRepos
	db *gorm.DB
}

func NewIncentiveIsoNsoDataReposImpl(ctx context.Context, db *gorm.DB) (IncentiveIsoNsoDataRepos, error) {
	return &IncentiveIsoNsoDataReposImpl{db: db}, nil
}

//

func (s *IncentiveIsoNsoDataReposImpl) SetDbConn(db *gorm.DB) IncentiveIsoNsoDataRepos {
	s.db = db
	return s
}

func (s *IncentiveIsoNsoDataReposImpl) FindByCondition(ctx context.Context, conditions map[string]interface{}, columns []string) ([]*web_esop2.IncentiveIsoNsoData, error) {

	var list []*web_esop2.IncentiveIsoNsoData
	query := s.db.Scopes(s.OfCompany(ctx)).Scopes(s.OfGroup(ctx)).Scopes(s.AddQuery(conditions))
	if len(columns) > 0 {
		query = query.Select(columns)
	}
	err := query.Order("id").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (s *IncentiveIsoNsoDataReposImpl) CountByCondition(ctx context.Context, conditions map[string]interface{}) (int64, error) {

	var num int64
	query := s.db.Model(&web_esop2.IncentiveIsoNsoData{}).Scopes(s.OfCompany(ctx)).Scopes(s.OfGroup(ctx)).Scopes(s.AddQuery(conditions))
	err := query.Count(&num).Error

	if error2.Is(err, gorm.ErrRecordNotFound) {
		return num, nil
	}
	if err != nil {
		return 0, err
	}
	return num, nil
}

func (s *IncentiveIsoNsoDataReposImpl) GetOptionType(ctx context.Context, conditions map[string]interface{}) (map[uint32]string, error) {
	var data []struct {
		GrantId     uint32
		GrantPrice  decimal.NullDecimal
		IsoTotalNum int64
		NsoTotalNum int64
	}
	query := s.db.Model(&web_esop2.IncentiveIsoNsoData{}).Scopes(s.OfCompany(ctx)).Scopes(s.OfGroup(ctx)).Scopes(s.AddQuery(conditions))
	err := query.Group("grant_id,grant_price").Select("grant_id,grant_price,sum(iso_num) as iso_total_num, sum(nso_num) as nso_total_num").Scan(&data).Error
	if err != nil {
		return nil, err
	}

	optionTypeMap := make(map[uint32]string)
	for _, d := range data {
		if !d.GrantPrice.Decimal.IsZero() {
			if d.IsoTotalNum > 0 && d.NsoTotalNum > 0 {
				optionTypeMap[d.GrantId] = enum.OptionTypeISONSO
			} else if d.IsoTotalNum > 0 {
				optionTypeMap[d.GrantId] = enum.OptionTypeISO
			} else if d.NsoTotalNum > 0 {
				optionTypeMap[d.GrantId] = enum.OptionTypeNSO
			} else {

				optionTypeMap[d.GrantId] = enum.OptionTypeISO
			}
		} else {
			optionTypeMap[d.GrantId] = enum.OptionTypeEmpty
		}
	}

	return optionTypeMap, nil
}

func (s *IncentiveIsoNsoDataReposImpl) Create(ctx context.Context, mod *web_esop2.IncentiveIsoNsoData) error {
	if err := s.db.Create(mod).Error; err != nil {
		return err
	}
	instance, _ := GetInstance(ctx, mod, int32(mod.Id))
	if err := instance.SetConn(s.db).LogCreate(ctx); err != nil {
		return err
	}
	return nil
}

func (s *IncentiveIsoNsoDataReposImpl) Update(ctx context.Context, id int32, updateInfo map[string]interface{}) error {
	err := s.db.Model(&web_esop2.IncentiveIsoNsoData{}).Scopes(s.OfCompany(ctx)).Scopes(s.OfGroup(ctx)).Where("id", id).Updates(updateInfo).Error
	if err != nil {
		return err
	}
	instance, _ := GetInstance(ctx, &web_esop2.IncentiveIsoNsoData{}, id)
	if err := instance.SetConn(s.db).LogUpdate(ctx); err != nil {
		return err
	}
	return nil
}

func (s *IncentiveIsoNsoDataReposImpl) Delete(ctx context.Context, employeeId int32, conditions map[string]interface{}) error {
	return s.db.Model(&web_esop2.IncentiveIsoNsoData{}).
		Scopes(s.OfCompany(ctx)).
		Scopes(s.OfGroup(ctx)).
		Scopes(s.AddQuery(conditions)).
		Where("employee_id", employeeId).
		Delete(&web_esop2.IncentiveIsoNsoData{}).Error
}
