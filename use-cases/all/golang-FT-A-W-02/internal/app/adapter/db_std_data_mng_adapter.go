package adapter

import (
	"context"

	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/error_util"

	"github.com/samber/lo"
	"gitlab.futunn.com/infra/frpc/pkg/log"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"

	pb "gitlab.futunn.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	"gitlab.futunn.com/infra/frpc/pkg/errors"

	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/base"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/std_data_mng"
)

type dbStdDataMng struct{}

func NewDbStdDataMng() *dbStdDataMng {
	return &dbStdDataMng{}
}

func queryCommNotMatched(qcomm *pb.QueryComm, ins *std_data_mng.TableInstance, tableName string) bool {
	return !(qcomm.GetDate() == ins.Date &&
		qcomm.GetMarket() == ins.Market &&
		(qcomm.GetIdentifier() == ins.Identifier || (qcomm.GetIdentifier() == "realtime" && ins.Identifier == "std")) &&
		tableName == ins.TName)
}

func (m *dbStdDataMng) QueryTableInstance(
	ctx context.Context,
	stdDBName string,
	tableName string,
	queryComm *pb.QueryComm,
	insID int64,
) (std_data_mng.TableInstance, error) {
	db, err := base.NewDB(ctx, stdDBName)
	if err != nil {
		log.Warnf(ctx, "NewDB failed %v", err)
		return std_data_mng.TableInstance{}, errors.WithMessagef(err, "connect db failed %v", "std_data_mng ")
	}
	if insID != 0 {
		ins, err := std_data_mng.NewTableTableInstance(db).GetByID(ctx, insID)
		if err != nil {
			return std_data_mng.TableInstance{}, errors.Wrapf(err, "try to query instance error, id=%d", insID)
		}
		if queryCommNotMatched(queryComm, ins, tableName) {
			return std_data_mng.TableInstance{}, errors.Errorf(
				"query cond not matched, insID=%d, qmarket=%d, qdate=%d, qident=%s",
				insID,
				queryComm.GetMarket(),
				queryComm.GetDate(),
				queryComm.GetIdentifier(),
			)
		}
		return *ins, nil
	}

	if queryComm.GetIdentifier() == "realtime" {
		return queryRealtimeIncludeExpired(ctx, db, tableName, queryComm)
	}
	var stdOpts = map[base.SqlArg]interface{}{
		base.NewSqlArg("market", "="):     queryComm.GetMarket(),
		base.NewSqlArg("date", "="):       queryComm.GetDate(),
		base.NewSqlArg("identifier", "="): queryComm.GetIdentifier(),
		base.NewSqlArg("t_name", "="):     tableName,
	}

	tableInstance := std_data_mng.NewTableTableInstance(db)
	resList, err := tableInstance.QueryList(ctx, stdOpts)
	if err != nil {
		log.Warnf(ctx, "QueryList failed %v", err)
		return std_data_mng.TableInstance{}, errors.WithMessagef(err, "query std mng fail %v", stdOpts)
	}
	if len(resList) == 0 {
		log.Warnf(ctx, "Query TableInstance , but table %v not generated, %v", tableName, stdOpts)
		return std_data_mng.TableInstance{}, error_util.InstanceNotExistsErrorInfo
	}

	if len(resList) > 1 {
		log.Warnf(ctx, "QueryList %v  find data len > 1, %v", tableName, stdOpts)
	}
	return resList[0], nil
}

func queryRealtimeIncludeExpired(
	ctx context.Context,
	db *gorm.DB,
	tableName string,
	queryComm *pb.QueryComm,
) (std_data_mng.TableInstance, error) {
	opts := map[base.SqlArg]interface{}{
		base.NewSqlArg("market", "="):      queryComm.GetMarket(),
		base.NewSqlArg("date", "="):        queryComm.GetDate(),
		base.NewSqlArg("identifier", "in"): []string{"realtime", "std"},
		base.NewSqlArg("t_name", "="):      tableName,
	}
	tableInstance := std_data_mng.NewTableTableInstance(db)
	res, err := tableInstance.QueryIncludeExpired(ctx, opts)
	if err != nil {
		return std_data_mng.TableInstance{}, errors.Wrapf(err, "fail to query table instance, %+v", opts)
	}

	stdIns, ok := lo.Find(res, func(item std_data_mng.TableInstance) bool {
		return item.Identifier == "std" &&
			item.Status == int32(pb.DataStatus_DATA_STATUS_EXPOSED) &&
			item.Expired == 0
	})
	if ok {
		return stdIns, nil
	}

	rtIns, ok := lo.Find(res, func(item std_data_mng.TableInstance) bool {
		return item.Identifier == "realtime" &&
			item.Status == int32(pb.DataStatus_DATA_STATUS_EXPOSED) &&
			item.Expired == 0
	})
	if ok {
		return rtIns, nil
	}

	expiredInstances := lo.Filter(res, func(item std_data_mng.TableInstance, _ int) bool {
		return item.Identifier == "realtime" &&
			item.Status == int32(pb.DataStatus_DATA_STATUS_EXPIRED) &&
			item.Expired != 0
	})
	if len(expiredInstances) == 0 {
		return std_data_mng.TableInstance{}, error_util.InstanceNotExistsErrorInfo
	}
	if len(expiredInstances) == 1 {
		return expiredInstances[0], nil
	}
	return lo.MaxBy(expiredInstances, func(a std_data_mng.TableInstance, b std_data_mng.TableInstance) bool {
		return a.Expired > b.Expired
	}), nil
}

func (m *dbStdDataMng) QuerySupportTableName(ctx context.Context, stdDbName string, market int32) (tableList []string, err error) {
	db, err := base.NewDB(ctx, stdDbName)
	if err != nil {
		log.Warnf(ctx, "NewDB failed %v", err)
		err = errors.WithMessagef(err, "connect db failed %v", "std_data_mng ")
		return
	}

	var stdOpts = map[base.SqlArg]interface{}{
		base.NewSqlArg("market", "="): market,
	}
	supportTable := std_data_mng.NewTableSupportedTableName(db)
	resList, err := supportTable.QueryList(ctx, stdOpts)
	if err != nil {
		log.Warnf(ctx, "QueryList failed %v", err)
		err = errors.WithMessagef(err, "query std mng fail %v", stdOpts)
		return
	}

	for _, table := range resList {
		tableList = append(tableList, table.TName)
	}
	return
}

func (m *dbStdDataMng) QueryPositionPartitionInfo(
	ctx context.Context,
	stdDBName string,
	positionIDList []string,
	market int32,
) ([]std_data_mng.PositionPartitionInfo, error) {
	db, err := base.NewDB(ctx, stdDBName)
	if err != nil {
		log.Warnf(ctx, "QueryPositionPartitionInfo NewDB failed %v", err)
		return nil, errors.WithMessagef(err, "connect db failed %v", "std_data_mng ")
	}

	stdOpts := map[base.SqlArg]any{
		base.NewSqlArg("market", "="):       market,
		base.NewSqlArg("position_id", "in"): positionIDList,
	}
	positionPartitionInfoTable := std_data_mng.NewTablePositionPartitionInfo(db)
	resList, err := positionPartitionInfoTable.QueryList(ctx, stdOpts)
	if err != nil {
		log.Warnf(ctx, "positionPartitionInfoTable QueryList failed %v", err)
		return nil, errors.WithMessagef(err, "query std mng fail %v", stdOpts)
	}
	return resList, nil
}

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
