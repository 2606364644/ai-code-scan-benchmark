package customize_field

import (
	"context"

	"gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/entity"
)

type DataLogic struct {
	ctx          context.Context
	settingRepos SettingReposInterface
	dataRepos    DataReposInterface
}

func (l *DataLogic) GetFieldValues(settingEntity *entity.CustomizeFieldSettingEntity) ([]string, error) {
	return l.dataRepos.GetFieldValues(settingEntity.Type, settingEntity.FieldId)
}
