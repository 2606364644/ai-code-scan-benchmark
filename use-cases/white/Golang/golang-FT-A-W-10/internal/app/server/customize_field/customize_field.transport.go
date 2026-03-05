

package customize_field

import (
	context "context"

	proto "github.com/golang/protobuf/proto"
	pb "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/pb/customize_field_pb"
	service "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/service/customize_field"
	_ "gitlab.futunn.com/golang/srpc"
	registry "gitlab.futunn.com/infra/frpc/pkg/server/registry"
	xrpc "gitlab.futunn.com/infra/frpc/pkg/server/xrpc"
	_ "gitlab.futunn.com/infra/template/protoc-gen-validate/validate"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

func init() {
	registry.RegisterByProto(NewCustomizeFieldServiceTransport(NewCustomizeFieldServiceEndpoint(service.NewCustomizeFieldService())), pb.GenServiceDescriptor_51afc572c165efb4())
}

type customizeFieldService struct {
	test                       xrpc.Handler
	setCustomizeData           xrpc.Handler
	grantActiveBind            xrpc.Handler
	getCustomizeData           xrpc.Handler
	listAbleCustomize          xrpc.Handler
	getIntegratedData          xrpc.Handler
	checkSetCustomizeData      xrpc.Handler
	renderList                 xrpc.Handler
	addCustomize               xrpc.Handler
	updateCustomize            xrpc.Handler
	getCustomizeValuesByName   xrpc.Handler
	getEmpCustomizeValueByName xrpc.Handler
	getAllField                xrpc.Handler
}

func NewCustomizeFieldServiceTransport(set CustomizeFieldServiceEndpoint) service.CustomizeFieldService {
	return &customizeFieldService{
		test:                       xrpc.NewXServer(set.TestEndpoint),
		setCustomizeData:           xrpc.NewXServer(set.SetCustomizeDataEndpoint),
		grantActiveBind:            xrpc.NewXServer(set.GrantActiveBindEndpoint),
		getCustomizeData:           xrpc.NewXServer(set.GetCustomizeDataEndpoint),
		listAbleCustomize:          xrpc.NewXServer(set.ListAbleCustomizeEndpoint),
		getIntegratedData:          xrpc.NewXServer(set.GetIntegratedDataEndpoint),
		checkSetCustomizeData:      xrpc.NewXServer(set.CheckSetCustomizeDataEndpoint),
		renderList:                 xrpc.NewXServer(set.RenderListEndpoint),
		addCustomize:               xrpc.NewXServer(set.AddCustomizeEndpoint),
		updateCustomize:            xrpc.NewXServer(set.UpdateCustomizeEndpoint),
		getCustomizeValuesByName:   xrpc.NewXServer(set.GetCustomizeValuesByNameEndpoint),
		getEmpCustomizeValueByName: xrpc.NewXServer(set.GetEmpCustomizeValueByNameEndpoint),
		getAllField:                xrpc.NewXServer(set.GetAllFieldEndpoint),
	}
}

func (e customizeFieldService) Test(ctx context.Context, request *pb.TestReq, response *pb.TestRsp) error {
	rsp, err := e.test.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TestRsp))
	}
	return err
}

func (e customizeFieldService) SetCustomizeData(ctx context.Context, request *pb.SetCustomizeDataReq, response *pb.SuccessRsp) error {
	rsp, err := e.setCustomizeData.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.SuccessRsp))
	}
	return err
}

func (e customizeFieldService) GrantActiveBind(ctx context.Context, request *pb.GrantActiveBindReq, response *pb.SuccessRsp) error {
	rsp, err := e.grantActiveBind.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.SuccessRsp))
	}
	return err
}

func (e customizeFieldService) GetCustomizeData(ctx context.Context, request *pb.GetCustomizeDataReq, response *pb.CustomizeData) error {
	rsp, err := e.getCustomizeData.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.CustomizeData))
	}
	return err
}

func (e customizeFieldService) ListAbleCustomize(ctx context.Context, request *pb.ListAbleCustomizeReq, response *pb.ListAbleCustomizeRsp) error {
	rsp, err := e.listAbleCustomize.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.ListAbleCustomizeRsp))
	}
	return err
}

func (e customizeFieldService) GetIntegratedData(ctx context.Context, request *pb.GetIntegratedDataReq, response *pb.GetIntegratedDataRsp) error {
	rsp, err := e.getIntegratedData.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.GetIntegratedDataRsp))
	}
	return err
}

func (e customizeFieldService) CheckSetCustomizeData(ctx context.Context, request *pb.CheckSetCustomizeDataReq, response *pb.CheckSetCustomizeDataRsp) error {
	rsp, err := e.checkSetCustomizeData.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.CheckSetCustomizeDataRsp))
	}
	return err
}

func (e customizeFieldService) RenderList(ctx context.Context, request *pb.RenderListReq, response *pb.RenderListRsp) error {
	rsp, err := e.renderList.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.RenderListRsp))
	}
	return err
}

func (e customizeFieldService) AddCustomize(ctx context.Context, request *pb.AddCustomizeReq, response *pb.SuccessRsp) error {
	rsp, err := e.addCustomize.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.SuccessRsp))
	}
	return err
}

func (e customizeFieldService) UpdateCustomize(ctx context.Context, request *pb.CustomizeField, response *pb.SuccessRsp) error {
	rsp, err := e.updateCustomize.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.SuccessRsp))
	}
	return err
}

func (e customizeFieldService) GetCustomizeValuesByName(ctx context.Context, request *pb.GetCustomizeValuesByNameReq, response *pb.GetCustomizeValuesByNameRsp) error {
	rsp, err := e.getCustomizeValuesByName.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.GetCustomizeValuesByNameRsp))
	}
	return err
}

func (e customizeFieldService) GetEmpCustomizeValueByName(ctx context.Context, request *pb.GetEmpCustomizeValueByNameReq, response *pb.GetEmpCustomizeValueByNameRsp) error {
	rsp, err := e.getEmpCustomizeValueByName.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.GetEmpCustomizeValueByNameRsp))
	}
	return err
}

func (e customizeFieldService) GetAllField(ctx context.Context, request *pb.GetAllFieldReq, response *pb.GetAllFieldRsp) error {
	rsp, err := e.getAllField.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.GetAllFieldRsp))
	}
	return err
}
