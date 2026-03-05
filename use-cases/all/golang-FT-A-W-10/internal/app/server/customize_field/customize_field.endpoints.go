

package customize_field

import (
	context "context"

	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	pb "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/pb/customize_field_pb"
	service "gitlab.futunn.com/esop-micro/customize-field-svr/internal/app/service/customize_field"
	_ "gitlab.futunn.com/golang/srpc"
	chain "gitlab.futunn.com/infra/frpc/pkg/middleware/chain"
	_ "gitlab.futunn.com/infra/template/protoc-gen-validate/validate"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type CustomizeFieldServiceEndpoint struct {
	TestEndpoint                       endpoint.Endpoint
	SetCustomizeDataEndpoint           endpoint.Endpoint
	GrantActiveBindEndpoint            endpoint.Endpoint
	GetCustomizeDataEndpoint           endpoint.Endpoint
	ListAbleCustomizeEndpoint          endpoint.Endpoint
	GetIntegratedDataEndpoint          endpoint.Endpoint
	CheckSetCustomizeDataEndpoint      endpoint.Endpoint
	RenderListEndpoint                 endpoint.Endpoint
	AddCustomizeEndpoint               endpoint.Endpoint
	UpdateCustomizeEndpoint            endpoint.Endpoint
	GetCustomizeValuesByNameEndpoint   endpoint.Endpoint
	GetEmpCustomizeValueByNameEndpoint endpoint.Endpoint
	GetAllFieldEndpoint                endpoint.Endpoint
}

func NewCustomizeFieldServiceEndpoint(svc service.CustomizeFieldService) CustomizeFieldServiceEndpoint {
	var testEndpoint endpoint.Endpoint
	testEndpoint = genTestEndpoint(svc)
	testEndpoint = chain.ServerFilterChain(testEndpoint)

	var setCustomizeDataEndpoint endpoint.Endpoint
	setCustomizeDataEndpoint = genSetCustomizeDataEndpoint(svc)
	setCustomizeDataEndpoint = chain.ServerFilterChain(setCustomizeDataEndpoint)

	var grantActiveBindEndpoint endpoint.Endpoint
	grantActiveBindEndpoint = genGrantActiveBindEndpoint(svc)
	grantActiveBindEndpoint = chain.ServerFilterChain(grantActiveBindEndpoint)

	var getCustomizeDataEndpoint endpoint.Endpoint
	getCustomizeDataEndpoint = genGetCustomizeDataEndpoint(svc)
	getCustomizeDataEndpoint = chain.ServerFilterChain(getCustomizeDataEndpoint)

	var listAbleCustomizeEndpoint endpoint.Endpoint
	listAbleCustomizeEndpoint = genListAbleCustomizeEndpoint(svc)
	listAbleCustomizeEndpoint = chain.ServerFilterChain(listAbleCustomizeEndpoint)

	var getIntegratedDataEndpoint endpoint.Endpoint
	getIntegratedDataEndpoint = genGetIntegratedDataEndpoint(svc)
	getIntegratedDataEndpoint = chain.ServerFilterChain(getIntegratedDataEndpoint)

	var checkSetCustomizeDataEndpoint endpoint.Endpoint
	checkSetCustomizeDataEndpoint = genCheckSetCustomizeDataEndpoint(svc)
	checkSetCustomizeDataEndpoint = chain.ServerFilterChain(checkSetCustomizeDataEndpoint)

	var renderListEndpoint endpoint.Endpoint
	renderListEndpoint = genRenderListEndpoint(svc)
	renderListEndpoint = chain.ServerFilterChain(renderListEndpoint)

	var addCustomizeEndpoint endpoint.Endpoint
	addCustomizeEndpoint = genAddCustomizeEndpoint(svc)
	addCustomizeEndpoint = chain.ServerFilterChain(addCustomizeEndpoint)

	var updateCustomizeEndpoint endpoint.Endpoint
	updateCustomizeEndpoint = genUpdateCustomizeEndpoint(svc)
	updateCustomizeEndpoint = chain.ServerFilterChain(updateCustomizeEndpoint)

	var getCustomizeValuesByNameEndpoint endpoint.Endpoint
	getCustomizeValuesByNameEndpoint = genGetCustomizeValuesByNameEndpoint(svc)
	getCustomizeValuesByNameEndpoint = chain.ServerFilterChain(getCustomizeValuesByNameEndpoint)

	var getEmpCustomizeValueByNameEndpoint endpoint.Endpoint
	getEmpCustomizeValueByNameEndpoint = genGetEmpCustomizeValueByNameEndpoint(svc)
	getEmpCustomizeValueByNameEndpoint = chain.ServerFilterChain(getEmpCustomizeValueByNameEndpoint)

	var getAllFieldEndpoint endpoint.Endpoint
	getAllFieldEndpoint = genGetAllFieldEndpoint(svc)
	getAllFieldEndpoint = chain.ServerFilterChain(getAllFieldEndpoint)

	return CustomizeFieldServiceEndpoint{
		TestEndpoint:                       testEndpoint,
		SetCustomizeDataEndpoint:           setCustomizeDataEndpoint,
		GrantActiveBindEndpoint:            grantActiveBindEndpoint,
		GetCustomizeDataEndpoint:           getCustomizeDataEndpoint,
		ListAbleCustomizeEndpoint:          listAbleCustomizeEndpoint,
		GetIntegratedDataEndpoint:          getIntegratedDataEndpoint,
		CheckSetCustomizeDataEndpoint:      checkSetCustomizeDataEndpoint,
		RenderListEndpoint:                 renderListEndpoint,
		AddCustomizeEndpoint:               addCustomizeEndpoint,
		UpdateCustomizeEndpoint:            updateCustomizeEndpoint,
		GetCustomizeValuesByNameEndpoint:   getCustomizeValuesByNameEndpoint,
		GetEmpCustomizeValueByNameEndpoint: getEmpCustomizeValueByNameEndpoint,
		GetAllFieldEndpoint:                getAllFieldEndpoint,
	}
}

func genGetCustomizeValuesByNameEndpoint(service service.CustomizeFieldService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.GetCustomizeValuesByNameReq)
		rsp := &pb.GetCustomizeValuesByNameRsp{}
		err = service.GetCustomizeValuesByName(ctx, req, rsp)
		return rsp, err
	}
}
