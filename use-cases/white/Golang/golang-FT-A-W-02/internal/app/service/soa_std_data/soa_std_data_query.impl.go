package soa_std_data

import (
	"context"

	"github.com/css_group/soa_std_data_query/internal/app/adapter"
	pb "github.com/css_group/soa_std_data_query/internal/app/pb/soa_std_data_pb"
	proto "github.com/golang/protobuf/proto"
	_ "github.com/golang/srpc"
	"github.com/infra/frpc/pkg/errors"
	"github.com/infra/frpc/pkg/log"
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
