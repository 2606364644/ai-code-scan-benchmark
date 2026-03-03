package adapter

import (
	"context"

	"gitlab.futunn.com/infra/frpc/pkg/log"

	"gitlab.futunn.com/infra/frpc/pkg/errors"

	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/base"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/std_data_mng"
)

type dbStdDataMng struct{}

func (m *dbStdDataMng) QueryBizTypeInfo(
	ctx context.Context,
	stdDBName string,
	market int32,
) ([]std_data_mng.BizTypeInfo, error) {
	db, err := base.NewDB(ctx, stdDBName)
	if err != nil {
		log.Warnf(ctx, "QueryBizTypeInfo NewDB failed %v", err)
		return nil, errors.WithMessagef(err, "connect db failed %v", "std_data_mng ")
	}
	stdOpts := map[base.SqlArg]any{
		base.NewSqlArg("market", "="):   market,
		base.NewSqlArg("biz_type", "<"): 10000,
	}
	bizTypeInfoTable := std_data_mng.NewTableBizTypeInfo(db)
	resList, err := bizTypeInfoTable.QueryList(ctx, stdOpts)
	if err != nil {
		log.Warnf(ctx, "QueryBizTypeInfo QueryList failed %v", err)
		return nil, errors.WithMessagef(err, "query QueryBizTypeInfo fail %v", stdOpts)
	}
	return resList, nil
}
