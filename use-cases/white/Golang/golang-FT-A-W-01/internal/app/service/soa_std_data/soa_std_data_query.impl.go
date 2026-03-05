

package soa_std_data

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	proto "github.com/golang/protobuf/proto"
	"github.com/samber/lo"
	clearing_api "gitlab.futunn.com/artifact-go/clearing-recon/api/clearingrecon"
	clearing_pb "gitlab.futunn.com/artifact-go/clearing-recon/pb/clearingrecon"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/adapter"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/client/soa_std_data"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/error_util"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/base"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/std_data_mng"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/model/db/tbl_template"
	pb "gitlab.futunn.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/service/handler"
	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/utils"
	_ "gitlab.futunn.com/golang/srpc"
	"gitlab.futunn.com/infra/frpc/pkg/client/registry"
	"gitlab.futunn.com/infra/frpc/pkg/errors"
	"gitlab.futunn.com/infra/frpc/pkg/log"
	"gitlab.futunn.com/infra/frpc/pkg/middleware/mwcontext"
	"gitlab.futunn.com/infra/frpc/pkg/middleware/serviceinfo"
	"gitlab.futunn.com/infra/frpc/pkg/sd/lb"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type soaStdDataQueryImpl struct{}

var (
	GStdDbName                  = "std_data_mng"
	GTblTradeDetail             = "trade_detail"
	GTblFlowSummary             = "flow_summary"
	GTblUserLedgerPortfolio     = "user_ledger_portfolio"
	GTblUserLedgerCash          = "user_ledger_cash"
	GTblUserSettlementPortfolio = "user_settlement_portfolio"
	GTblUserSettlementCash      = "user_settlement_cash"
)

var (
	GTblDailyInterest                    = "daily_interest"
	GTblDailySecuritiesBorrowingInterest = "daily_securities_borrowing_interest"
	GTblDailySecurityPortfolioFee        = "daily_security_portfolio_fee"
	GTblFlowFee                          = "flow_fee"
)

const marketCutOffProcessType = 3

func NewSoaStdDataQueryImpl() SoaStdDataQuery {
	return soaStdDataQueryImpl{}
}

func (e soaStdDataQueryImpl) QueryUserLedgerPortfolio(
	ctx context.Context,
	request *pb.UserLedgerPortfolioReq,
	response *pb.UserLedgerPortfolioRsp,
) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryUserLedgerPortfolio CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryUserLedgerPortfolio CheckRequstQueryCommData failed")
	}
	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	userLedgerPortfolio := tbl_template.UserLedgerPortfolio{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &userLedgerPortfolio)
	if err != nil {
		log.Warnf(ctx, "QueryUserLedgerPortfolio CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryUserLedgerPortfolio CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &userLedgerPortfolio)
	if err != nil {
		log.Warnf(ctx, "QueryUserLedgerPortfolio CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryUserLedgerPortfolio CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblUserLedgerPortfolio, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, " user_ledger_portfolio QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " user_ledger_portfolio QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm user_ledger_portfolio failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm user_ledger_portfolio fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.UserLedgerPortfolioItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.UserLedgerPortfolioItem)
		item.PositionId = item.OpenFillId
		response.Items = append(response.Items, item)
	}

	return nil
}

func (e soaStdDataQueryImpl) QueryUserLedgerPortfolioForCrypto(ctx context.Context, request *pb.UserLedgerPortfolioReq, response *pb.UserLedgerPortfolioRsp) error {

	cond, ok := lo.Find(request.GetQueryComm().GetCondFields(), func(cond *pb.CondField) bool {
		return cond.GetFieldName() == "account_id" && len(cond.GetInt64List()) > 0
	})
	if !ok {
		return fmt.Errorf("only support account_id in cond_fields")
	}
	accountIds := lo.Map(cond.GetInt64List(), func(id int64, _ int) uint64 {
		return uint64(id)
	})

	var err error
	items := make([]*pb.UserLedgerPortfolioItem, 0)

	if request.GetQueryComm().GetStartId() <= 1 {
		items, err = handler.NewQueryCryptoHandler().
			QueryCryptoPosition(ctx, uint32(request.GetQueryComm().GetMarket()),
				uint32(request.GetQueryComm().GetDate()), accountIds)
		if err != nil {
			return errors.WithMessagef(err, "QueryUserLedgerPortfolioForCrypto failed")
		}
	}
	response.SetItems(items)
	response.SetInstanceInfo(&pb.InstanceInfo{
		Date:  proto.Int32(request.GetQueryComm().GetDate()),
		MaxId: proto.Uint64(uint64(len(items))),
	})
	return nil
}

func (e soaStdDataQueryImpl) QueryUserLedgerPortfolioForFx(ctx context.Context, request *pb.UserLedgerPortfolioReq, response *pb.UserLedgerPortfolioRsp) error {

	cond, ok := lo.Find(request.GetQueryComm().GetCondFields(), func(cond *pb.CondField) bool {
		return cond.GetFieldName() == "account_id" && len(cond.GetInt64List()) > 0
	})
	if !ok {
		return fmt.Errorf("only support account_id in cond_fields")
	}
	accountIds := lo.Map(cond.GetInt64List(), func(id int64, _ int) uint64 {
		return uint64(id)
	})

	var err error
	items := make([]*pb.UserLedgerPortfolioItem, 0)

	if request.GetQueryComm().GetStartId() <= 1 {
		items, err = handler.NewQueryFxHandler().
			QueryFxPosition(ctx, uint32(request.GetQueryComm().GetMarket()),
				uint32(request.GetQueryComm().GetDate()), accountIds)
		if err != nil {
			return errors.WithMessagef(err, "QueryUserLedgerPortfolioForFx failed")
		}
	}
	response.SetItems(items)
	response.SetInstanceInfo(&pb.InstanceInfo{
		Date:  proto.Int32(request.GetQueryComm().GetDate()),
		MaxId: proto.Uint64(uint64(len(items))),
	})
	return nil
}

func (e soaStdDataQueryImpl) QueryTradeDetailForCrypto(ctx context.Context, request *pb.TradeDetailReq, response *pb.TradeDetailRsp) error {

	cond, ok := lo.Find(request.GetQueryComm().GetCondFields(), func(cond *pb.CondField) bool {
		return cond.GetFieldName() == "account_id" && len(cond.GetInt64List()) > 0
	})
	if !ok {
		return fmt.Errorf("only support account_id in cond_fields")
	}
	accountIds := lo.Map(cond.GetInt64List(), func(id int64, _ int) uint64 {
		return uint64(id)
	})

	var err error
	items := make([]*pb.TradeDetailItem, 0)

	if request.GetQueryComm().GetStartId() <= 1 {
		items, err = handler.NewQueryCryptoHandler().
			QueryCryptoTrade(ctx, uint32(request.GetQueryComm().GetMarket()),
				uint32(request.GetQueryComm().GetDate()), accountIds)
		if err != nil {
			return errors.WithMessagef(err, "QueryTradeDetailForCrypto failed")
		}
	}
	response.SetItems(items)
	response.SetInstanceInfo(&pb.InstanceInfo{
		Date:  proto.Int32(request.GetQueryComm().GetDate()),
		MaxId: proto.Uint64(uint64(len(items))),
	})
	return nil
}

func (e soaStdDataQueryImpl) QueryTradeDetailForFx(ctx context.Context, request *pb.TradeDetailReq, response *pb.TradeDetailRsp) error {

	cond, ok := lo.Find(request.GetQueryComm().GetCondFields(), func(cond *pb.CondField) bool {
		return cond.GetFieldName() == "account_id" && len(cond.GetInt64List()) > 0
	})
	if !ok {
		return fmt.Errorf("only support account_id in cond_fields")
	}
	accountIds := lo.Map(cond.GetInt64List(), func(id int64, _ int) uint64 {
		return uint64(id)
	})

	var err error
	items := make([]*pb.TradeDetailItem, 0)

	if request.GetQueryComm().GetStartId() <= 1 {
		items, err = handler.NewQueryFxHandler().
			QueryFxTradeDetail(ctx, uint32(request.GetQueryComm().GetMarket()),
				uint32(request.GetQueryComm().GetDate()), accountIds)
		if err != nil {
			return errors.WithMessagef(err, "QueryTradeDetailForFx failed")
		}
	}
	response.SetItems(items)
	response.SetInstanceInfo(&pb.InstanceInfo{
		Date:  proto.Int32(request.GetQueryComm().GetDate()),
		MaxId: proto.Uint64(uint64(len(items))),
	})
	return nil
}

func (e soaStdDataQueryImpl) QueryUserLedgerCash(ctx context.Context, request *pb.UserLedgerCashReq, response *pb.UserLedgerCashRsp) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryUserLedgerCash CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryUserLedgerCash CheckRequstQueryCommData failed")
	}
	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	userLedgerCash := tbl_template.UserLedgerCash{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &userLedgerCash)
	if err != nil {
		log.Warnf(ctx, "QueryUserLedgerCash CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryUserLedgerCash CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &userLedgerCash)
	if err != nil {
		log.Warnf(ctx, "QueryUserLedgerCash CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryUserLedgerCash CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblUserLedgerCash, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, " user_ledger_cash QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " user_ledger_cash QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm user_ledger_cash failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm user_ledger_cash fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.UserLedgerCashItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.UserLedgerCashItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (e soaStdDataQueryImpl) QueryUserSettlementPortfolio(ctx context.Context, request *pb.UserSettlementPortfolioReq, response *pb.UserSettlementPortfolioRsp) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryUserSettlementPortfolio CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryUserSettlementPortfolio CheckRequstQueryCommData failed")
	}
	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	userSettlementPortfolio := tbl_template.UserSettlementPortfolio{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &userSettlementPortfolio)
	if err != nil {
		log.Warnf(ctx, "QueryUserSettlementPortfolio CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryUserSettlementPortfolio CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &userSettlementPortfolio)
	if err != nil {
		log.Warnf(ctx, "QueryUserSettlementPortfolio CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryUserSettlementPortfolio CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblUserSettlementPortfolio, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, " user_settlement_portfolio QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " user_settlement_portfolio QueryTableInstance failed %v", err)
	}
	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm user_settlement_portfolio failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm user_settlement_portfolio fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.UserSettlementPortfolioItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.UserSettlementPortfolioItem)
		item.PositionId = item.OpenFillId
		response.Items = append(response.Items, item)
	}

	return nil
}

func (e soaStdDataQueryImpl) QueryUserSettlementCash(ctx context.Context, request *pb.UserSettlementCashReq, response *pb.UserSettlementCashRsp) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryUserSettlementCash CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryUserSettlementCash CheckRequstQueryCommData failed")
	}
	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	userSettlementCash := tbl_template.UserSettlementCash{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &userSettlementCash)
	if err != nil {
		log.Warnf(ctx, "QueryUserSettlementCash CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryUserSettlementCash CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &userSettlementCash)
	if err != nil {
		log.Warnf(ctx, "QueryUserSettlementCash CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryUserSettlementCash CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblUserSettlementCash, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, " user_settlement_cash QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " user_settlement_cash QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm user_settlement_cash failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm user_settlement_cash fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.UserSettlementCashItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.UserSettlementCashItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (e soaStdDataQueryImpl) QueryFlowSummary(ctx context.Context, request *pb.FlowSummaryReq, response *pb.FlowSummaryRsp) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryFlowSummary CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryFlowSummary CheckRequstQueryCommData failed")
	}
	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	flowSummary := tbl_template.FlowSummary{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &flowSummary)
	if err != nil {
		log.Warnf(ctx, "QueryFlowSummary CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryFlowSummary CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &flowSummary)
	if err != nil {
		log.Warnf(ctx, "QueryFlowSummary CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryFlowSummary CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblFlowSummary, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, " flow_summary QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " flow_summary QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm flow_summary failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm flow_summary fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.FlowSummaryItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.FlowSummaryItem)
		response.Items = append(response.Items, item)
	}
	return nil
}

func reflectPbMsg(t reflect.Type, v interface{}, retFields []string) reflect.Value {
	itemPtr := reflect.New(t)
	var numPbField int = t.NumField()

	fieldDecimalMap := make(map[string]struct{})

	fieldInt8Map := make(map[string]struct{})

	fieldMap := make(map[string]struct{})

	fieldBoolMap := make(map[string]struct{})

	modelReflect := reflect.ValueOf(v)
	for i := 0; i < numPbField; i++ {
		if strings.HasPrefix(t.Field(i).Name, "XXX_") {
			continue
		}

		if !modelReflect.FieldByName(t.Field(i).Name).IsValid() {
			continue
		}

		if modelReflect.FieldByName(t.Field(i).Name).Type().String() == "decimal.Decimal" {
			fieldDecimalMap[t.Field(i).Name] = struct{}{}
		}

		if modelReflect.FieldByName(t.Field(i).Name).Type().String() == "int8" {
			fieldInt8Map[t.Field(i).Name] = struct{}{}
		}

		if t.Field(i).Type.String() == "*bool" {
			fieldBoolMap[t.Field(i).Name] = struct{}{}
		}
		fieldMap[t.Field(i).Name] = struct{}{}
	}
	needRetMap := make(map[string]struct{})
	if len(retFields) > 0 {
		for _, v := range retFields {
			if _, ok := fieldMap[utils.ToPascalCase(v)]; ok {
				needRetMap[utils.ToPascalCase(v)] = struct{}{}
			}
		}
	} else {
		needRetMap = fieldMap
	}

	for i := 0; i < t.NumField(); i++ {

		if strings.HasPrefix(t.Field(i).Name, "XXX_") {
			continue
		}
		newValuePtr := reflect.New(t.Field(i).Type.Elem())
		fieldName := t.Field(i).Name

		if _, ok := needRetMap[fieldName]; ok {
			if _, ok := fieldBoolMap[fieldName]; ok {
				boolValue := int32(reflect.ValueOf(v).FieldByName(fieldName).Int())
				if boolValue == 0 {
					newValuePtr.Elem().Set(reflect.ValueOf(false))
				} else {
					newValuePtr.Elem().Set(reflect.ValueOf(true))
				}
			} else if _, ok := fieldDecimalMap[fieldName]; ok {
				strValue := fmt.Sprintf("%v", reflect.ValueOf(v).FieldByName(fieldName))
				newValuePtr.Elem().Set(reflect.ValueOf(strValue))
			} else if _, ok := fieldInt8Map[fieldName]; ok {
				int32Value := int32(reflect.ValueOf(v).FieldByName(fieldName).Int())
				newValuePtr.Elem().Set(reflect.ValueOf(int32Value))
			} else {
				newValuePtr.Elem().Set(reflect.ValueOf(v).FieldByName(fieldName))
			}

			itemPtr.Elem().Field(i).Set(newValuePtr)
		}
	}
	return itemPtr
}

func (e soaStdDataQueryImpl) QueryTradeDetail(ctx context.Context, request *pb.TradeDetailReq, response *pb.TradeDetailRsp) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryTradeDetail CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryTradeDetail CheckRequstQueryCommData failed")
	}

	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	tradeDetail := tbl_template.TradeDetail{}

	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &tradeDetail)
	if err != nil {
		log.Warnf(ctx, "QueryTradeDetail CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryTradeDetail CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &tradeDetail)
	if err != nil {
		log.Warnf(ctx, "QueryTradeDetail CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryTradeDetail CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblTradeDetail, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, " trade_detail QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " trade_detail QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm trade_detail failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm trade_detail fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}
	log.Infof(ctx, "QueryComm trade_detail success get res len is %v", len(retList))
	for _, v := range retList {
		t := reflect.TypeOf(&pb.TradeDetailItem{}).Elem()

		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.TradeDetailItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (e soaStdDataQueryImpl) QueryStdDataReady(ctx context.Context, request *pb.StdDataReadyReq, response *pb.StdDataReadyRsp) error {
	log.Infof(ctx, "QueryStdDataReady request %v", request)

	if utils.GetUseProxy() && request.GetIdentifier() == "realtime" && utils.IsProxySupportMarket(request.GetMarket()) {

		err := SetAllTableStatus(ctx, request, response, true)
		if err != nil {
			return errors.WithMessagef(err, "SetAllTableReady failed %v", err)
		}
	}

	db, err := base.NewDB(ctx, GStdDbName)
	if err != nil {
		log.Warnf(ctx, "NewDB failed %v", err)
		return errors.WithMessagef(err, "connect db failed %v", "std_data_mng ")
	}
	supportTableList := GetSupportTableMap(request.GetMarket())
	requestTable := request.GetTName()

	var requestTableList []string
	if len(requestTable) == 0 {
		requestTableList = make([]string, 0, len(supportTableList))
		requestTableList = append(requestTableList, supportTableList...)
	} else {

		requestTableList = make([]string, 0)
		requestTableList = append(requestTableList, requestTable)
	}
	var idents []string
	if request.GetIdentifier() == "realtime" {
		idents = append(idents, "realtime", "std")
	} else {
		idents = append(idents, request.GetIdentifier())
	}

	opts := map[base.SqlArg]interface{}{
		base.NewSqlArg("market", "="):      request.GetMarket(),
		base.NewSqlArg("date", "="):        request.GetDate(),
		base.NewSqlArg("identifier", "in"): idents,
		base.NewSqlArg("t_name", "in"):     requestTableList,
	}
	stdDataMng := std_data_mng.NewTableTableInstance(db)
	resList, err := stdDataMng.QueryIncludeExpired(ctx, opts)
	if err != nil {
		log.Warnf(ctx, "QueryList failed %v", err)
		return errors.WithMessagef(err, "query std mng fail %v", opts)
	}

	type typedInstance struct {
		tName      string
		identifier string
	}

	groupedTableInstances := lo.GroupBy(resList, func(item std_data_mng.TableInstance) typedInstance {
		return typedInstance{
			tName:      item.TName,
			identifier: item.Identifier,
		}
	})

	for _, requestTName := range requestTableList {
		stdIns := groupedTableInstances[typedInstance{
			tName:      requestTName,
			identifier: "std",
		}]
		stdIns = lo.Filter(stdIns, func(item std_data_mng.TableInstance, index int) bool {
			return item.Status == int32(pb.DataStatus_DATA_STATUS_EXPOSED) &&
				item.Expired == 0
		})

		if request.GetIdentifier() == "std" {
			if len(stdIns) > 0 {
				response.DataReady = append(response.DataReady, &pb.StdDataReadyItem{
					TName:      proto.String(requestTName),
					Ready:      proto.Bool(true),
					SettleTime: proto.Uint64(stdIns[0].SpUpdateTime),
				})
			} else {
				response.DataReady = append(response.DataReady, &pb.StdDataReadyItem{
					TName:      proto.String(requestTName),
					Ready:      proto.Bool(false),
					SettleTime: proto.Uint64(0),
				})
			}
			continue
		}

		requestedIns := groupedTableInstances[typedInstance{
			tName:      requestTName,
			identifier: request.GetIdentifier(),
		}]
		exposedRequestedIns := lo.Filter(requestedIns, func(item std_data_mng.TableInstance, _ int) bool {
			return item.Status == int32(pb.DataStatus_DATA_STATUS_EXPOSED) &&
				item.Expired == 0
		})
		expiredRequestedIns := lo.Filter(requestedIns, func(item std_data_mng.TableInstance, _ int) bool {
			return item.Status == int32(pb.DataStatus_DATA_STATUS_EXPIRED) &&
				item.Expired != 0
		})
		latestExpiredRequestedIns := lo.MaxBy(expiredRequestedIns, func(a std_data_mng.TableInstance, b std_data_mng.TableInstance) bool {
			return a.Expired > b.Expired
		})

		var ins std_data_mng.TableInstance
		if len(stdIns) > 0 {
			ins = stdIns[0]
		} else if len(requestedIns) > 0 && len(exposedRequestedIns) > 0 {
			ins = exposedRequestedIns[0]
		} else if len(expiredRequestedIns) > 0 {
			ins = latestExpiredRequestedIns
		}

		if ins.Id > 0 {

			response.DataReady = append(response.DataReady, &pb.StdDataReadyItem{
				TName:      proto.String(requestTName),
				Ready:      proto.Bool(true),
				SettleTime: proto.Uint64(ins.SpUpdateTime),
			})
		} else {
			response.DataReady = append(response.DataReady, &pb.StdDataReadyItem{
				TName:      proto.String(requestTName),
				Ready:      proto.Bool(false),
				SettleTime: proto.Uint64(0),
			})
		}

	}

	return nil
}

func (soaStdDataQueryImpl) QueryDailyInterest(ctx context.Context, request *pb.DailyInterestReq, response *pb.DailyInterestRsp) error {
	log.Infof(ctx, "QueryDailyInterest request %v", request)

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryDailyInterest CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryDailyInterest CheckRequstQueryCommData failed")
	}

	dailyInterest := tbl_template.DailyInterest{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &dailyInterest)
	if err != nil {
		log.Warnf(ctx, "QueryDailyInterest CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryDailyInterest CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &dailyInterest)
	if err != nil {
		log.Warnf(ctx, "QueryDailyInterest CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryDailyInterest CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblDailyInterest, request.GetQueryComm(), 0)
	if err != nil {
		log.Warnf(ctx, " daily_interest QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " daily_interest QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm daily_interest failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm daily_interest fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.DailyInterestItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.DailyInterestItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (soaStdDataQueryImpl) QueryDailySecuritiesBorrowingInterest(ctx context.Context, request *pb.DailySecuritiesBorrowingInterestReq, response *pb.DailySecuritiesBorrowingInterestRsp) error {
	log.Infof(ctx, "QueryDailySecuritiesBorrowingInterest request %v", request)

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryDailySecuritiesBorrowingInterest CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryDailySecuritiesBorrowingInterest CheckRequstQueryCommData failed")
	}

	dailySecuritiesBorrowingInterest := tbl_template.DailySecuritiesBorrowingInterest{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &dailySecuritiesBorrowingInterest)
	if err != nil {
		log.Warnf(ctx, "QueryDailySecuritiesBorrowingInterest CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryDailySecuritiesBorrowingInterest CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &dailySecuritiesBorrowingInterest)
	if err != nil {
		log.Warnf(ctx, "QueryDailySecuritiesBorrowingInterest CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryDailySecuritiesBorrowingInterest CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblDailySecuritiesBorrowingInterest, request.GetQueryComm(), 0)
	if err != nil {
		log.Warnf(ctx, " daily_securities_borrowing_interest QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " daily_securities_borrowing_interest QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm daily_securities_borrowing_interest failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm daily_securities_borrowing_interest fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.DailySecuritiesBorrowingInterestItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.DailySecuritiesBorrowingInterestItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (soaStdDataQueryImpl) QueryDailySecurityPortfolioFee(ctx context.Context, request *pb.DailySecurityPortfolioFeeReq, response *pb.DailySecurityPortfolioFeeRsp) error {
	log.Infof(ctx, "QueryDailySecurityPortfolioFee request %v", request)

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryDailySecurityPortfolioFee CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryDailySecurityPortfolioFee CheckRequstQueryCommData failed")
	}

	dailySecurityPortfolioFee := tbl_template.DailySecurityPortfolioFee{}
	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &dailySecurityPortfolioFee)
	if err != nil {
		log.Warnf(ctx, "QueryDailySecurityPortfolioFee CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryDailySecurityPortfolioFee CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &dailySecurityPortfolioFee)
	if err != nil {
		log.Warnf(ctx, "QueryDailySecurityPortfolioFee CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryDailySecurityPortfolioFee CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblDailySecurityPortfolioFee, request.GetQueryComm(), 0)
	if err != nil {
		log.Warnf(ctx, " daily_security_portfolio_fee QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, " daily_security_portfolio_fee QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm daily_security_portfolio_fee failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm daily_security_portfolio_fee fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
	}

	for _, v := range retList {
		t := reflect.TypeOf(&pb.DailySecurityPortfolioFeeItem{}).Elem()
		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.DailySecurityPortfolioFeeItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (soaStdDataQueryImpl) QueryFlowFee(ctx context.Context, request *pb.FlowFeeReq, response *pb.FlowFeeRsp) error {
	functionName := utils.GetNameOfCaller()
	tableName := GetTableNameFromMethodName(functionName)
	log.Infof(ctx, "function: %s request %v", functionName, request)

	usedProxy, err := UseProxy(ctx, tableName, request.GetQueryComm())
	if err != nil {
		return errors.WithMessagef(err, "query use proxy or not failed")
	}

	if usedProxy {
		log.Infof(ctx, "functionName: %s, use proxy", tableName)
		return ForwardRequest(ctx, tableName, functionName, request, response, request.GetQueryComm())
	}

	if err := UseStdWhenReady(ctx, tableName, request.GetQueryComm()); err != nil {
		return errors.WithMessagef(err, "query use std or not failed")
	}

	if err := CheckRequstQueryCommData(request.GetQueryComm()); err != nil {
		log.Warnf(ctx, "QueryFlowFee CheckRequstQueryCommData failed %v", err)
		return errors.WithMessagef(err, "QueryFlowFee CheckRequstQueryCommData failed")
	}

	SetDefaultIdentifierAsStd(ctx, request.GetQueryComm())

	sess, err := utils.ParseSessionInfo(request.GetQueryComm())
	if err != nil {
		return err
	}

	flowFee := tbl_template.FlowFee{}

	retFields, err := CheckRequstQueryCommField(request.GetQueryComm(), &flowFee)
	if err != nil {
		log.Warnf(ctx, "QueryFlowFee CheckRequstQueryCommField failed %v", err)
		return errors.WithMessagef(err, "QueryFlowFee CheckRequstQueryCommField failed")
	}

	commOpts, err := CheckRequstQueryCondFields(ctx, request.GetQueryComm(), &flowFee)
	if err != nil {
		log.Warnf(ctx, "QueryFlowFee CheckRequstQueryCondFields failed %v", err)
		return errors.WithMessagef(err, "QueryFlowFee CheckRequstQueryCondFields failed")
	}

	DbStdDataMng := adapter.NewDbStdDataMng()
	stdDataMng, err := DbStdDataMng.QueryTableInstance(ctx, GStdDbName, GTblFlowFee, request.GetQueryComm(), sess.TableInstanceID)
	if err != nil {
		log.Warnf(ctx, "flow_fee QueryTableInstance failed %v", err)
		if errors.Is(err, error_util.InstanceNotExistsErrorInfo) {
			return nil
		}
		return errors.WithMessagef(err, "flow_fee QueryTableInstance failed %v", err)
	}

	dbComm := adapter.NewDbCommonTable()
	retList, maxId, err := dbComm.QueryComm(ctx, stdDataMng, commOpts)
	if err != nil {
		log.Warnf(ctx, "QueryComm flow_fee failed %v opt %v", err, commOpts)
		return errors.WithMessagef(err, "QueryComm flow_fee fail %v", commOpts)
	}

	response.InstanceInfo = &pb.InstanceInfo{
		MaxId:      proto.Uint64(maxId),
		SettleTime: proto.Uint64(stdDataMng.SpUpdateTime),
		Date:       proto.Int32(stdDataMng.Date),
		Persist:    utils.MakePersistSessionInfo(stdDataMng.Id).Format(),
	}
	log.Infof(ctx, "QueryComm flow_fee success get res len is %v", len(retList))

	for _, v := range retList {
		t := reflect.TypeOf(&pb.FlowFeeItem{}).Elem()

		itemPtr := reflectPbMsg(t, v, retFields)
		item := itemPtr.Interface().(*pb.FlowFeeItem)
		response.Items = append(response.Items, item)
	}

	return nil
}

func (e soaStdDataQueryImpl) QueryPositionPartitionInfo(ctx context.Context, request *pb.PositionPartitionInfoReq, response *pb.PositionPartitionInfoRsp) error {
	log.Infof(ctx, "QueryPositionPartitionInfo request %v", request)

	if err := CheckPositionPartitionInfoReq(ctx, request); err != nil {
		log.Warnf(ctx, "QueryPositionPartitionInfo CheckPositionPartitionInfoReq failed %v", err)
		return errors.WithMessagef(err, "QueryPositionPartitionInfo CheckPositionPartitionInfoReq failed")
	}
	dbStdDataMng := adapter.NewDbStdDataMng()
	retList, err := dbStdDataMng.QueryPositionPartitionInfo(ctx, GStdDbName, request.GetPositionIdList(), request.GetMarket())
	if err != nil {
		log.Warnf(ctx, "QueryPositionPartitionInfo failed %v opt %v", err, request)
		return errors.WithMessagef(err, "QueryPositionPartitionInfo fail %v", request)
	}
	for _, v := range retList {
		t := reflect.TypeOf(&pb.PositionPartitionInfoItem{}).Elem()

		itemPtr := reflectPbMsg(t, v, []string{})
		item := itemPtr.Interface().(*pb.PositionPartitionInfoItem)
		response.Items = append(response.Items, item)
	}
	return nil
}

func (e soaStdDataQueryImpl) QueryChangeBizType(ctx context.Context, request *pb.QueryBizTypeReq, response *pb.QueryBizTypeRsp) error {
	log.Infof(ctx, "QueryChangeBizType request %v", request)

	dbStdDataMng := adapter.NewDbStdDataMng()
	retList, err := dbStdDataMng.QueryBizTypeInfo(ctx, GStdDbName, request.GetMarketId())
	if err != nil {
		log.Warnf(ctx, "QueryChangeBizType failed %v opt %v", err, request)
		return errors.WithMessagef(err, "QueryChangeBizType fail %v", request)
	}

	for _, v := range retList {
		bizTypeInfo := &pb.BizTypeItem{
			BizType: proto.Uint32(uint32(v.BizType)),
			NameEn:  proto.String(""),
			NameSc:  proto.String(""),
			NameTc:  proto.String(""),
		}

		if v.NameEn.Valid && v.NameEn.String != "" {
			bizTypeInfo.TypeName = proto.String(v.NameEn.String)
			bizTypeInfo.NameEn = proto.String(v.NameEn.String)
		}
		if v.NameSc.Valid && v.NameSc.String != "" {
			bizTypeInfo.TypeName = proto.String(v.NameSc.String)
			bizTypeInfo.NameSc = proto.String(v.NameSc.String)
		}
		if v.NameTc.Valid && v.NameTc.String != "" {
			bizTypeInfo.TypeName = proto.String(v.NameTc.String)
			bizTypeInfo.NameTc = proto.String(v.NameTc.String)
		}
		response.PortfolioBizTypeList = append(response.PortfolioBizTypeList, bizTypeInfo)
	}
	return nil
}

func UseProxy(ctx context.Context, tableName string, comm *pb.QueryComm) (bool, error) {

	if !utils.GetUseProxy() {
		return false, nil
	}

	if comm.GetIdentifier() == "proxy" {
		return true, nil
	}

	sess, err := utils.ParseSessionInfo(comm)
	if err != nil {
		return true, nil
	}

	if comm.GetPersist() != "" && sess.Source != utils.SourceStdMng {
		return true, nil
	}

	if comm.GetIdentifier() != "realtime" {
		return false, nil
	}

	db, err := base.NewDB(ctx, GStdDbName)
	if err != nil {
		return false, errors.WithMessagef(err, "connect db failed %v", "std_data_mng ")
	}

	stdDataMng := std_data_mng.NewTableTableInstance(db)
	maxDate, err := stdDataMng.GetExposedMaxDate(ctx, comm.GetMarket(), tableName, "std")
	if err != nil {
		return false, errors.WithMessagef(err, "get exposed max date failed %v", tableName)
	}

	if maxDate >= comm.GetDate() {
		return false, nil
	}

	if !utils.IsProxySupportMarket(comm.GetMarket()) {
		return false, nil
	}

	if lo.Contains([]int32{7, 9}, comm.GetMarket()) &&
		!lo.Contains([]string{GTblTradeDetail, GTblUserLedgerPortfolio}, tableName) {
		log.Infof(ctx, "market %d not support proxy for table %s", comm.GetMarket(), tableName)
		return false, nil
	}

	return true, nil
}

func ProxyCtx(ctx context.Context, tableName string, market int32) (context.Context, error) {
	key := fmt.Sprintf("%s_%d", tableName, market)
	cfg, ok := utils.GlobProxyEndpointCfgs.Cfgs[key]
	if !ok {
		return ctx, errors.Errorf("proxy config not found, for tableName: %s, key: %s", tableName, key)
	}

	log.Infof(ctx, "proxy config: %v, tableName: %s, key: %s", cfg, tableName, key)

	serviceID, err := cfg.GetServiceId()
	if err != nil {
		return ctx, errors.WithMessagef(err, "get service id failed, for tableName: %s", tableName)
	}

	methodID, err := cfg.GetMethodId()
	if err != nil {
		return ctx, errors.WithMessagef(err, "get method id failed, for tableName: %s, key: %s", tableName, key)
	}

	log.Debugf(ctx, "proxy serviceID: %s, methodID: %s, key: %s", serviceID, methodID, key)
	newCtx := serviceinfo.WithOptionsContext(ctx,
		serviceinfo.SetRemoteServiceID(serviceID),
		serviceinfo.SetRemoteMethodID(methodID),
	)
	newCtx = lb.WithOptionsContext(newCtx, lb.SetAddress(cfg.Address))
	return newCtx, nil
}

func ForwardRequest(ctx context.Context, tableName, methodName string, request, response any, comm *pb.QueryComm) error {
	newCtx, err := ProxyCtx(ctx, tableName, comm.GetMarket())
	if err != nil {
		return errors.WithMessagef(err, "forward request failed, could not get proxy ctx, for tableName: %s", tableName)
	}

	configKey, _ := mwcontext.FromClientConfig(ctx, soa_std_data.SoaStdDataQuery{})
	ep, err := registry.GetEndpointByConfig(configKey, "SoaStdDataQuery", methodName)
	if err != nil {
		return errors.WithMessagef(err, "forward request failed, could not get endpoint, for tableName: %s", tableName)
	}

	rsp, err := ep(newCtx, request)
	if err != nil {
		return errors.WithMessagef(err, "forward request failed, for tableName: %s", tableName)
	}

	reflect.ValueOf(response).Elem().Set(reflect.ValueOf(rsp).Elem())

	if comm.GetNotPadding() {
		return nil
	}

	err = PadForwardResp(ctx, response, comm)
	if err != nil {
		return errors.WithMessagef(err, "forward request failed, could not pad, for tableName: %s",
			tableName)
	}

	return err
}

func GetTableNameFromMethodName(methodName string) string {
	return utils.SnakeCase(strings.TrimPrefix(methodName, "Query"))
}

func UseStdWhenReady(ctx context.Context, tableName string, comm *pb.QueryComm) error {
	if comm.GetIdentifier() == "std" {
		return nil
	}

	db, err := base.NewDB(ctx, GStdDbName)
	if err != nil {
		return errors.WithMessagef(errors.WithStack(err), "connect db failed %v", "std_data_mng ")
	}

	stdDataMng := std_data_mng.NewTableTableInstance(db)
	maxDate, err := stdDataMng.GetExposedMaxDate(ctx, comm.GetMarket(), tableName, "std")
	if err != nil {
		return errors.WithMessagef(errors.WithStack(err), "get exposed max date failed %v", tableName)
	}

	if maxDate >= comm.GetDate() {
		comm.SetIdentifier("std")
	}
	return nil
}

func SetAllTableStatus(ctx context.Context, request *pb.StdDataReadyReq, response *pb.StdDataReadyRsp, ready bool) error {
	if !utils.IsProxySupportMarket(request.GetMarket()) {
		return nil
	}

	tables := make([]string, 0)
	if request.GetTName() != "" {
		tables = append(tables, request.GetTName())
	} else {
		dbStdDataMng := adapter.NewDbStdDataMng()
		stdDbName := "std_data_mng"
		supportTableList, err := dbStdDataMng.QuerySupportTableName(ctx, stdDbName, request.GetMarket())
		if err != nil {
			return errors.WithMessagef(errors.WithStack(err), "query support table name failed %v", request.GetMarket())
		}
		tables = append(tables, supportTableList...)
	}

	for _, tableName := range tables {
		response.DataReady = append(response.DataReady, &pb.StdDataReadyItem{
			TName:      proto.String(tableName),
			Ready:      proto.Bool(ready),
			SettleTime: proto.Uint64(0),
		})
	}
	return nil
}

func GetMarketCutOffDate(ctx context.Context, market int32, enableMarket uint32) (uint32, error) {
	req := &clearing_pb.GetLatestConfirmApprovalTaskReq{
		Market:           proto.Uint32(uint32(market)),
		EnableMarketList: []uint32{enableMarket},
		ProcessType:      []int32{marketCutOffProcessType},
	}
	rsp, err := clearing_api.GetLatestConfirmApprovalTask(ctx, req)
	if err != nil {
		log.Errorf(ctx, "GetLatestConfirmApprovalTask failed, err: %v", err)
		return 0, errors.WithStack(err)
	}
	for _, task := range rsp.GetTaskList() {
		if enableMarket == task.GetEnableMarket() {
			return task.GetClearingDate(), nil
		}
	}
	return 0, errors.WithStack(errors.NewErrRPCInvokeFail(-1, "enable market not found"))
}

func (e soaStdDataQueryImpl) QueryExtraInfo(ctx context.Context, request *pb.QueryExtraInfoReq, response *pb.QueryExtraInfoRsp) error {
	log.Infof(ctx, "QueryExtraInfo request %v", request)

	handler, err := handler.NewQueryExtraInfoHandler()
	if err != nil {
		return errors.WithMessagef(err, "NewQueryExtraInfoHandler failed")
	}

	err = handler.QueryExtraInfo(ctx, request, response)
	if err != nil {
		return errors.WithMessagef(err, "QueryExtraInfo failed")
	}
	return nil
}

func (e soaStdDataQueryImpl) QueryTableInstanceChecksum(ctx context.Context, request *pb.TableInstanceChecksumReq,
	response *pb.TableInstanceChecksumRsp) error {
	log.Infof(ctx, "QueryTableInstanceChecksum request %v", request)

	handler, err := handler.NewQueryTableInstanceChecksumHandler()
	if err != nil {
		return errors.WithMessagef(err, "NewQueryTableInstanceChecksumHandler failed")
	}

	err = handler.QueryTableInstanceChecksum(ctx, request, response)
	if err != nil {
		log.Errorf(ctx, "QueryTableInstanceChecksum failed, err: %v", err)
		return errors.Wrap(err, "QueryTableInstanceChecksum failed")
	}
	return nil
}
