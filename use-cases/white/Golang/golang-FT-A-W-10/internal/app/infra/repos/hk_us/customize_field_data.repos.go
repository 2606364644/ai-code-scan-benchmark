package hk_us

import (
	"context"

	"github.com/esop-golang/dali_common_kms_tool/pkg/crypto"
	"github.com/esop-micro/customize-field-svr/internal/app/helper/logger"
	"github.com/esop-micro/customize-field-svr/internal/app/infra/repos"
	"github.com/infra/frpc/pkg/log"
	"github.com/infra/frpc/pkg/thirdparty/db/gorm"
)

type CustomizeFieldDataRepos struct {
	*repos.BaseRepos
	ctx       context.Context
	db        *gorm.DB
	noDecrypt bool
	crypt     *crypto.Helper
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
