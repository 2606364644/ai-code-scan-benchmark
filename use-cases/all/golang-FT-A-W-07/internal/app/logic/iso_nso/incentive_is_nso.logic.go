package iso_nso

import (
	"context"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gitlab.futunn.com/esop-golang/report"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/contract/dto"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/entity/is_nso_entity"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/helper/logger"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/infra/repos"
	"gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/model/db/web_esop2"
	pb "gitlab.futunn.com/esop-micro/grant-biz-svr/internal/app/pb/employee_pb"
	"gitlab.futunn.com/infra/frpc/pkg/log"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	gorm2 "gorm.io/gorm"
)

type IncentiveIsoNosLogic interface {

	QueryIsoNso(ctx context.Context, param *dto.IsoQueryParam) ([]*is_nso_entity.IsoNsoEntity, error)

	CheckEmployeeTaxResidency(ctx context.Context, employeeIds []int32) ([]*pb.Employee, []int32, []int32, error)

	ExecuteCalculateTask(ctx context.Context, employeeId int32, noCompare bool, noOccupy bool) (*is_nso_entity.IsoNsoTaskEntity, error)

	GetEmployeeIds(ctx context.Context) ([]int32, error)

	AdjustGrantIsoActive(ctx context.Context, employeeIds []int32, noEmployeeIds []int32, isActive string) error
}

type IncentiveIsoNosLogicImpl struct {
	db               *gorm.DB
	isoNsoDataRepos  repos.IncentiveIsoNsoDataRepos
	isoNsoTaskRepos  repos.IncentiveIsoNsoTaskRepos
	isoNsoGrantRepos repos.IncentiveIsoNsoGrantRepos
	isoNsoUseRepos   repos.IncentiveIsoNsoUseRepos
}

func (l *IncentiveIsoNosLogicImpl) ExecuteCalculateTask(ctx context.Context, employeeId int32, noCompare bool, noOccupy bool) (*is_nso_entity.IsoNsoTaskEntity, error) {
	defer func() {
		if i := recover(); i != nil {
			logger.Warn(ctx, "IncentiveIsoNosLogicImpl ExecuteCalculateTask 计算 panic", log.Any("employeeId", employeeId))
		}
	}()
	err := l.setNewDb(ctx)
	if err != nil {
		return nil, err
	}
	logger.Info(ctx, "IncentiveIsoNosLogicImpl ExecuteCalculateTask Begin",
		log.Any("employeeId", employeeId),
		log.Any("noCompare", noCompare),
		log.Any("noOccupy", noOccupy))

	taskEntity, employeeInfo, grantList, isoGrantList, err := l.fullCalculateData(ctx, employeeId)
	if err != nil {
		return nil, err
	}
	if employeeInfo == nil {
		logger.Warn(ctx, "IncentiveIsoNosLogicImpl grantList 当前无符合计算的员工信息，不进行计算", log.Any("employeeId", employeeId))
		return nil, nil
	}
	if len(grantList) <= 0 {
		logger.Warn(ctx, "IncentiveIsoNosLogicImpl grantList 当前无授予信息，不进行计算", log.Any("employeeId", employeeId))
		return nil, nil
	}

	calculator := NewIncentiveIsoNosCalculator()

	grantList, err = calculator.CalculatePrice(ctx, grantList)
	if err != nil {
		return nil, err
	}

	calculateData, err2 := calculator.Calculate(ctx, employeeInfo.GetTaxResidencyType(), grantList, isoGrantList, noOccupy)
	if err2 != nil {
		report.Error("ExecuteCalculateTask_Calculate_Error")
		logger.Error(ctx, "IncentiveIsoNosLogicImpl Calculate err", "IncentiveIsoNosLogicImpl Calculate 计算出现问题", log.Any("err", err2), log.Any("grantList", grantList))
		return nil, err2
	}

	if !noCompare {
		isUpdate := calculator.CompareTask(calculateData, taskEntity)
		if !isUpdate {
			logger.Info(ctx, "IncentiveIsoNosLogicImpl grantList 当前无授予信息无变化，不进行计算", log.Any("calculate", calculateData), log.Any("taskTmp", taskEntity))
			return nil, nil
		}
	}

	err = l.updateCalculateTask(ctx, employeeInfo, calculateData, taskEntity)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			return taskEntity, nil
		}
		return nil, err
	}

	return taskEntity, nil
}

func (l *IncentiveIsoNosLogicImpl) updateCalculateTask(ctx context.Context, employeeInfo *pb.Employee, calculate *is_nso_entity.CalculateSnapshot, taskEntity *is_nso_entity.IsoNsoTaskEntity) error {
	err := l.db.Transaction(func(tx *gorm2.DB) error {

		task, err := l.saveTask(ctx, tx, employeeInfo, calculate, taskEntity)
		if err != nil {
			return err
		}

		var ids []int32
		for _, item := range calculate.VestList {
			tmpId, err2 := l.saveIsoNso(ctx, tx, employeeInfo, item, task)
			if err2 != nil {
				return err2
			}
			ids = append(ids, tmpId)
		}

		if err = l.deleteIsoNso(ctx, tx, employeeInfo, ids); err != nil {
			return err
		}

		if err = l.updateGrantIso(ctx, tx, calculate.IsoGrantList); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}
func (l *IncentiveIsoNosLogicImpl) saveIsoNso(ctx context.Context, tx *gorm2.DB, employeeInfo *pb.Employee, vestIsoNso *is_nso_entity.VestIsoNsoSnapshot, task *is_nso_entity.IsoNsoTaskEntity) (int32, error) {
	var isoId int32

	if vestIsoNso.OriginRecord == nil {
		isoValue, _ := decimal.NewFromString(vestIsoNso.IsoNsoResult.IsoValue)
		nsoValue, _ := decimal.NewFromString(vestIsoNso.IsoNsoResult.NsoValue)
		grantPrice, _ := decimal.NewFromString(vestIsoNso.GrantPrice)
		record := &web_esop2.IncentiveIsoNsoData{
			CompanyId:     task.CompanyId,
			EmployeeId:    task.EmployeeId,
			GrantId:       vestIsoNso.GrantId,
			GrantDetailId: vestIsoNso.Id,
			GroupId:       employeeInfo.GetGroupId(),
			GrantPrice:    decimal.NullDecimal{Decimal: grantPrice, Valid: !grantPrice.IsZero()},
			IsoNum:        int32(vestIsoNso.IsoNsoResult.IsoNum),
			IsoValue:      isoValue,
			NsoNum:        int32(vestIsoNso.IsoNsoResult.NsoNum),
			NsoValue:      nsoValue,
			CalculateTime: int32(time.Now().Unix()),
			TaskId:        int32(task.Id),
			IsLock:        vestIsoNso.IsoNsoResult.IsLock,
		}
		err := l.isoNsoDataRepos.SetDbConn(tx).Create(ctx, record)
		if err != nil {
			if !strings.Contains(err.Error(), "Duplicate") {
				logger.Error(ctx, "IncentiveIsoNosLogicImpl Create ISO err", "IncentiveIsoNosLogicImpl Create 创建ISO错误", log.Any("err", err))
			}
			return 0, err
		}
		isoId = int32(record.Id)
	}

	if vestIsoNso.OriginRecord != nil {
		isoValue, _ := decimal.NewFromString(vestIsoNso.IsoNsoResult.IsoValue)
		nsoValue, _ := decimal.NewFromString(vestIsoNso.IsoNsoResult.NsoValue)
		if vestIsoNso.OriginRecord.IsoNum == int32(vestIsoNso.IsoNsoResult.IsoNum) &&
			vestIsoNso.OriginRecord.NsoNum == int32(vestIsoNso.IsoNsoResult.NsoNum) &&
			vestIsoNso.OriginRecord.IsoValue.Equal(isoValue) &&
			vestIsoNso.OriginRecord.NsoValue.Equal(nsoValue) &&
			vestIsoNso.OriginRecord.IsLock == vestIsoNso.IsoNsoResult.IsLock {
			return int32(vestIsoNso.OriginRecord.Id), nil
		}
		grantPrice, _ := decimal.NewFromString(vestIsoNso.GrantPrice)
		updateInfo := map[string]interface{}{
			"iso_num":   vestIsoNso.IsoNsoResult.IsoNum,
			"iso_value": vestIsoNso.IsoNsoResult.IsoValue,
			"nso_num":   vestIsoNso.IsoNsoResult.NsoNum,
			"nso_value": vestIsoNso.IsoNsoResult.NsoValue,
			"task_id":   task.Id,
			"is_lock":   vestIsoNso.IsoNsoResult.IsLock,
		}
		if !grantPrice.IsZero() {
			updateInfo["grant_price"] = grantPrice.StringFixed(8)
		} else {
			updateInfo["grant_price"] = nil
		}
		err := l.isoNsoDataRepos.SetDbConn(tx).Update(ctx, int32(vestIsoNso.OriginRecord.Id), updateInfo)
		if err != nil {
			logger.Error(ctx, "IncentiveIsoNosLogicImpl Update ISO err", "IncentiveIsoNosLogicImpl Update 修改ISO错误", log.Any("err", err))
			return 0, err
		}
		isoId = int32(vestIsoNso.OriginRecord.Id)
	}
	return isoId, nil
}
