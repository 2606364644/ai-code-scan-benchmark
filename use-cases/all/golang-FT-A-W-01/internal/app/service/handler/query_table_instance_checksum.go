package handler

import (
	"context"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/adapter"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/base"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/std_data_mng"
	pb "gitlab.futunn.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/utils"
	"gitlab.futunn.com/infra/frpc/pkg/errors"
	"google.golang.org/protobuf/proto"
)

const (
	StdDBName                             = "std_data_mng"
	FinalCheckTable                       = "final_check"
	DailyInterestTable                    = "daily_interest"
	DailySecuritiesBorrowingInterestTable = "daily_securities_borrowing_interest"
	DailySecurityPortfolioFeeTable        = "daily_security_portfolio_fee"
	FlowSummaryTable                      = "flow_summary"
	FlowFeeTable                          = "flow_fee"
	PositionPartitionInfoTable            = "position_partition_info"
	UserLedgerPortfolioTable              = "user_ledger_portfolio"
	UserLedgerCashTable                   = "user_ledger_cash"
	UserSettlementPortfolioTable          = "user_settlement_portfolio"
	UserSettlementCashTable               = "user_settlement_cash"
	TradeDetailTable                      = "trade_detail"
)

type FieldDescItem struct {
	Name  string
	Alias string
}

type GroupKeyDescItem struct {
	Name  string
	Alias string
}

type ChecksumItem struct {
	FieldItems    []FieldDescItem
	GroupKeyItems []GroupKeyDescItem
}

type SQLQueryMeta struct {
	FieldDescs    []FieldDescItem
	GroupKeyDescs []GroupKeyDescItem
	WhereSQL      string
}

func (c *SQLQueryMeta) GetQuerySQL(schema, table string, date int32) string {
	fields := make([]string, 0, len(c.FieldDescs))
	for _, field := range c.FieldDescs {
		fieldStr := fmt.Sprintf("%s as %s", field.Name, field.Alias)
		fields = append(fields, fieldStr)
	}

	groupKeyFeild := make([]string, 0, len(c.GroupKeyDescs))
	groupKey := make([]string, 0, len(c.GroupKeyDescs))
	for _, field := range c.GroupKeyDescs {
		fieldStr := fmt.Sprintf("%s as %s", field.Name, field.Alias)
		groupKeyFeild = append(groupKeyFeild, fieldStr)
		groupKey = append(groupKey, field.Name)
	}

	fieldSQL := strings.Join(fields, ", ")
	keySQL := strings.Join(groupKeyFeild, ", ")
	groupKeySQL := strings.Join(groupKey, ", ")
	whereSQL := ""
	if c.WhereSQL != "" {
		whereSQL = fmt.Sprintf(" where "+c.WhereSQL, date)
	}

	sql := fmt.Sprintf("select " + fieldSQL + ", " + keySQL + " from `" + schema + "`.`" +
		table + "` " + whereSQL + " group by " + groupKeySQL)
	return sql
}

var (
	sqlQueryMetaDict = map[string]SQLQueryMeta{
		DailyInterestTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "sum(interest_amount)", Alias: "interest_amount_sum"},
				{Name: "sum(interest)", Alias: "interest_sum"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "natural_date", Alias: "natural_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		DailySecuritiesBorrowingInterestTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "count(distinct symbol)", Alias: "symbol_count"},
				{Name: "sum(quantity)", Alias: "quantity_sum"},
				{Name: "sum(amount)", Alias: "amount_sum"},
				{Name: "sum(interest)", Alias: "interest_sum"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "natural_date", Alias: "natural_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		DailySecurityPortfolioFeeTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "sum(comb_fee)", Alias: "comb_fee_sum"},
				{Name: "sum(fee_gst)", Alias: "fee_gst_sum"},
				{Name: "sum(market_value)", Alias: "market_value_sum"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "natural_date", Alias: "natural_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		FlowFeeTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct fill_id)", Alias: "fill_id_count"},
				{Name: "sum(value)", Alias: "value_sum"},
				{Name: "count(distinct charging_id)", Alias: "charging_id_count"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "clearing_date", Alias: "clearing_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		FlowSummaryTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "count(distinct symbol)", Alias: "symbol_count"},
				{Name: "sum(quantity)", Alias: "quantity_sum"},
				{Name: "sum(net_amount)", Alias: "net_amount_sum"},
				{Name: "sum(total_fee)", Alias: "total_fee_sum"},
				{Name: "count(distinct fill_id)", Alias: "fill_id_count"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "clearing_date", Alias: "clearing_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		PositionPartitionInfoTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct position_id)", Alias: "position_id_count"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "open_date", Alias: "open_date"},
			},
			WhereSQL: "open_date = %d",
		},
		TradeDetailTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "count(distinct symbol)", Alias: "symbol_count"},
				{Name: "sum(quantity)", Alias: "quantity_sum"},
				{Name: "sum(net_amount)", Alias: "net_amount_sum"},
				{Name: "sum(total_fee)", Alias: "total_fee_sum"},
				{Name: "count(distinct fill_id)", Alias: "fill_id_count"},
				{Name: "count(distinct order_id)", Alias: "order_id_count"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "clearing_date", Alias: "clearing_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		UserLedgerCashTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "sum(amount)", Alias: "amount_sum"},
				{Name: "sum(settled)", Alias: "settled_sum"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "date", Alias: "date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		UserLedgerPortfolioTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "count(distinct symbol)", Alias: "symbol_count"},
				{Name: "sum(quantity)", Alias: "quantity_sum"},
				{Name: "sum(settled)", Alias: "settled_sum"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "date", Alias: "date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		UserSettlementCashTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "sum(amount)", Alias: "amount_sum"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "clearing_date", Alias: "clearing_date"},
				{Name: "settlement_date", Alias: "settlement_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
		UserSettlementPortfolioTable: {
			FieldDescs: []FieldDescItem{
				{Name: "count(*)", Alias: "record_count"},
				{Name: "count(distinct account_id)", Alias: "account_count"},
				{Name: "count(distinct symbol)", Alias: "symbol_count"},
				{Name: "sum(quantity)", Alias: "quantity_sum"},
			},
			GroupKeyDescs: []GroupKeyDescItem{
				{Name: "clearing_date", Alias: "clearing_date"},
				{Name: "settlement_date", Alias: "settlement_date"},
				{Name: "ccy", Alias: "ccy"},
			},
		},
	}
)

type QueryTableInstanceChecksumHandler interface {
	QueryTableInstanceChecksum(
		ctx context.Context,
		request *pb.TableInstanceChecksumReq,
		response *pb.TableInstanceChecksumRsp,
	) error
}

type QueryTableInstanceChecksumHandlerImpl struct {
}

func (impl *QueryTableInstanceChecksumHandlerImpl) QueryTableInstanceChecksum(
	ctx context.Context,
	request *pb.TableInstanceChecksumReq,
	response *pb.TableInstanceChecksumRsp,
) error {

	comm := pb.QueryComm{
		Market:     proto.Int32(request.GetMarket()),
		Date:       proto.Int32(request.GetDate()),
		Identifier: proto.String(request.GetIdentifier()),
	}

	dbStdDataMng := adapter.NewDbStdDataMng()
	instance, err := dbStdDataMng.QueryTableInstance(ctx, StdDBName, FinalCheckTable, &comm, 0)
	if err != nil {
		return errors.Wrap(err, "QueryTableInstance failed")
	}

	if instance.Status != int32(pb.DataStatus_DATA_STATUS_EXPOSED) {
		return errors.New("final check not ready")
	}

	tables := make([]string, 0)
	if request.GetTableName() != "" {
		tables = append(tables, request.GetTableName())
	}

	if len(tables) == 0 {
		supportTableList, err := dbStdDataMng.QuerySupportTableName(ctx, StdDBName, request.GetMarket())
		if err != nil {
			return errors.WithMessagef(errors.WithStack(err), "query support table name failed %v",
				request.GetMarket())
		}
		tables = append(tables, supportTableList...)
	}

	checksumItems := make([]*pb.TableInstanceChecksum, 0)
	for _, table := range tables {
		if table == PositionPartitionInfoTable {
			continue
		}

		checksum, err := GenTableInstanceChecksum(ctx, table, &comm)
		if err != nil {
			return errors.Wrap(err, "AddTableInstanceChecksum failed")
		}
		checksumItems = append(checksumItems, checksum)
	}

	if request.GetMarket() == int32(pb.Market_FUTURE) {
		positionPartitionInfoChecksum, err := GenPositionPartitionInfoChecksum(ctx, &comm)
		if err != nil {
			return errors.Wrap(err, "GenPositionPartitionInfoChecksum failed")
		}
		checksumItems = append(checksumItems, positionPartitionInfoChecksum)
	}

	response.SetTableInstanceChecksums(checksumItems)
	return nil
}

func GenTableInstanceChecksum(
	ctx context.Context,
	table string,
	comm *pb.QueryComm,
) (*pb.TableInstanceChecksum, error) {
	dbStdDataMng := adapter.NewDbStdDataMng()
	instance, err := dbStdDataMng.QueryTableInstance(ctx, StdDBName, table, comm, 0)
	if err != nil {
		return nil, errors.Wrap(err, "QueryTableInstance failed")
	}

	checksum, err := GenNormalTableChecksum(ctx, table, comm, instance)
	if err != nil {
		return nil, errors.Wrap(err, "GenNormalTableChecksum failed")
	}
	return checksum, nil
}

func GenNormalTableChecksum(
	ctx context.Context,
	table string,
	comm *pb.QueryComm,
	instance std_data_mng.TableInstance,
) (*pb.TableInstanceChecksum, error) {
	checksumItems, maxID, err := GenTableInstanceChecksumItems(ctx, instance)
	if err != nil {
		return nil, errors.Wrap(err, "GetTableInstanceChecksum failed")
	}

	instanceInfo := &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxID),
		SettleTime: proto.Uint64(instance.SpUpdateTime),
		Date:       proto.Int32(instance.Date),
		Persist:    utils.MakePersistSessionInfo(instance.Id).Format(),
	}

	checksum := &pb.TableInstanceChecksum{
		TableName:     proto.String(table),
		ChecksumItems: checksumItems,
		InstanceInfo:  instanceInfo,
	}
	return checksum, nil
}

func GenTableInstanceChecksumItems(
	ctx context.Context,
	instance std_data_mng.TableInstance,
) ([]*pb.TableInstanceChecksum_ChecksumItem, uint64, error) {
	maxID := uint64(0)
	maxIDSql := "select coalesce(max(id), 0) as max_id from `" + instance.TblSchema + "`.`" + instance.TblName + "`"
	db, err := base.NewDB(ctx, StdDBName)
	if err != nil {
		return nil, 0, errors.Wrap(err, "NewDB failed")
	}

	query := db.Raw(maxIDSql).Scan(&maxID)
	if query.Error != nil {
		return nil, 0, errors.Wrap(query.Error, "Query maxID failed")
	}

	checksumTable := std_data_mng.NewTableTableInstanceChecksum(db)
	checksumRecords, err := checksumTable.QueryByInsId(ctx, instance.Id)
	if err != nil {
		return nil, 0, errors.Wrap(err, "Query checksum from database failed")
	}

	if len(checksumRecords) == 0 {
		return []*pb.TableInstanceChecksum_ChecksumItem{}, maxID, nil
	}

	checksumItems := make([]*pb.TableInstanceChecksum_ChecksumItem, 0, len(checksumRecords))
	for _, record := range checksumRecords {

		fieldItems, err := record.GetFieldData()
		if err != nil {
			return nil, 0, errors.Wrap(err, "Failed to get field data")
		}

		groupKeyItems, err := record.GetGroupKeyData()
		if err != nil {
			return nil, 0, errors.Wrap(err, "Failed to get group key data")
		}

		checksumItem := &pb.TableInstanceChecksum_ChecksumItem{
			FieldItems:    make([]*pb.TableInstanceChecksum_FieldItem, 0, len(fieldItems)),
			GroupKeyItems: make([]*pb.TableInstanceChecksum_GroupKeyItem, 0, len(groupKeyItems)),
		}

		for _, field := range fieldItems {

			value, err := decimal.NewFromString(field.Value)
			if err != nil {
				return nil, 0, errors.Wrap(err, "Failed to parse field value: "+field.Value)
			}
			valueStr := value.Round(6).String()

			fieldItem := &pb.TableInstanceChecksum_FieldItem{
				Name:  proto.String(field.Name),
				Value: proto.String(valueStr),
			}
			checksumItem.FieldItems = append(checksumItem.FieldItems, fieldItem)
		}

		for _, groupKey := range groupKeyItems {
			groupKeyItem := &pb.TableInstanceChecksum_GroupKeyItem{
				Name:  proto.String(groupKey.Name),
				Value: proto.String(groupKey.Value),
			}
			checksumItem.GroupKeyItems = append(checksumItem.GroupKeyItems, groupKeyItem)
		}

		checksumItems = append(checksumItems, checksumItem)
	}

	return checksumItems, maxID, nil
}

func GenPositionPartitionInfoChecksum(
	ctx context.Context,
	comm *pb.QueryComm,
) (*pb.TableInstanceChecksum, error) {
	instance := std_data_mng.TableInstance{
		TName:        PositionPartitionInfoTable,
		TblSchema:    StdDBName,
		TblName:      PositionPartitionInfoTable,
		Status:       int32(pb.DataStatus_DATA_STATUS_EXPOSED),
		Expired:      0,
		SpUpdateTime: 0,
		Date:         0,
		Id:           0,
	}

	checksum, err := GenNormalTableChecksum(ctx, PositionPartitionInfoTable, comm, instance)
	if err != nil {
		return nil, errors.Wrap(err, "GenTableInstanceChecksum failed")
	}

	return checksum, nil
}

func NewQueryTableInstanceChecksumHandler() (QueryTableInstanceChecksumHandler, error) {
	return &QueryTableInstanceChecksumHandlerImpl{}, nil
}
