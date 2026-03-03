// genQueryTableInstanceChecksumEndpoint is to generate a warp endpoint
func genQueryTableInstanceChecksumEndpoint(service service.SoaStdDataQuery) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TableInstanceChecksumReq)
		rsp := &pb.TableInstanceChecksumRsp{}
		err = service.QueryTableInstanceChecksum(ctx, req, rsp)
		return rsp, err
	}
}