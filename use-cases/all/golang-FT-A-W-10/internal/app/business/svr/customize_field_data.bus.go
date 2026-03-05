package svr

import (
	"context"

	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/entity"
	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/logic/customize_field"
	pb "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/pb/customize_field_pb"
	"gorm.io/gorm"
)

type CustomizeFieldDataBus struct {
	settingLogic *customize_field.SettingLogic
	dataLogic    *customize_field.DataLogic
	db           *gorm.DB
	ctx          context.Context
	dataRepos    customize_field.DataReposInterface
}

func (b *CustomizeFieldDataBus) GetCustomizeValuesByName(request *pb.GetCustomizeValuesByNameReq, response *pb.GetCustomizeValuesByNameRsp) error {
	entityList, err := b.settingLogic.GetAbleSetting(request.GetType())
	if err != nil {
		return err
	}
	if entityList == nil {
		return nil
	}
	var theField *entity.CustomizeFieldSettingEntity
	for _, field := range entityList {
		if field.FieldName == request.GetName() {
			theField = field
			break
		}
	}
	if theField == nil {
		return nil
	}
	values, err2 := b.dataLogic.GetFieldValues(theField)
	if err2 != nil {
		return err
	}
	response.SetValues(values)
	return nil
}
