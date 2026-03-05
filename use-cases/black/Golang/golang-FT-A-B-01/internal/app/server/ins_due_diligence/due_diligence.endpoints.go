

package ins_due_diligence

import (
	context "context"

	endpoint "github.com/go-kit/kit/endpoint"
	proto "github.com/golang/protobuf/proto"
	_ "gitlab.futunn.com/golang/srpc"
	chain "gitlab.futunn.com/infra/frpc/pkg/middleware/chain"
	_ "gitlab.futunn.com/infra/template/protoc-gen-validate/validate"
	_ "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/pb/ins_due_diligence_enum_pb"
	pb "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/pb/ins_due_diligence_pb"
	service "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/service/ins_due_diligence"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

type InsDueDiligenceEndpoint struct {
	SampleEndpoint                     endpoint.Endpoint
	TaskListEndpoint                   endpoint.Endpoint
	ClaimTaskEndpoint                  endpoint.Endpoint
	ReleaseTaskEndpoint                endpoint.Endpoint
	TaskTodoEndpoint                   endpoint.Endpoint
	CreateTaskManualEndpoint           endpoint.Endpoint
	TaskLogEndpoint                    endpoint.Endpoint
	TaskDetailEndpoint                 endpoint.Endpoint
	TaskUpdateRemarkEndpoint           endpoint.Endpoint
	TaskAuditEndpoint                  endpoint.Endpoint
	TaskAuditLogEndpoint               endpoint.Endpoint
	TaskDetailNssListEndpoint          endpoint.Endpoint
	TaskDetailNssAuditEndpoint         endpoint.Endpoint
	TaskDetailNssEntityInfoEndpoint    endpoint.Endpoint
	TaskDetailNssWcResultsEndpoint     endpoint.Endpoint
	TaskDetailNssWcProfileEndpoint     endpoint.Endpoint
	TaskDetailNssWcResultAuditEndpoint endpoint.Endpoint
	TaskDetailNssWcResultsIdsEndpoint  endpoint.Endpoint
	TaskDetailCraInfoEndpoint          endpoint.Endpoint
	TaskDetailCraInfoSgEndpoint        endpoint.Endpoint
	EddTaskDataUploadEndpoint          endpoint.Endpoint
	EddTaskDataDeleteEndpoint          endpoint.Endpoint
	EddTaskDetailEndpoint              endpoint.Endpoint
	EddTaskAuditEndpoint               endpoint.Endpoint
}

func NewInsDueDiligenceEndpoint(svc service.InsDueDiligence) InsDueDiligenceEndpoint {
	var sampleEndpoint endpoint.Endpoint
	sampleEndpoint = genSampleEndpoint(svc)
	sampleEndpoint = chain.ServerFilterChain(sampleEndpoint)

	var taskListEndpoint endpoint.Endpoint
	taskListEndpoint = genTaskListEndpoint(svc)
	taskListEndpoint = chain.ServerFilterChain(taskListEndpoint)

	var claimTaskEndpoint endpoint.Endpoint
	claimTaskEndpoint = genClaimTaskEndpoint(svc)
	claimTaskEndpoint = chain.ServerFilterChain(claimTaskEndpoint)

	var releaseTaskEndpoint endpoint.Endpoint
	releaseTaskEndpoint = genReleaseTaskEndpoint(svc)
	releaseTaskEndpoint = chain.ServerFilterChain(releaseTaskEndpoint)

	var taskTodoEndpoint endpoint.Endpoint
	taskTodoEndpoint = genTaskTodoEndpoint(svc)
	taskTodoEndpoint = chain.ServerFilterChain(taskTodoEndpoint)

	var createTaskManualEndpoint endpoint.Endpoint
	createTaskManualEndpoint = genCreateTaskManualEndpoint(svc)
	createTaskManualEndpoint = chain.ServerFilterChain(createTaskManualEndpoint)

	var taskLogEndpoint endpoint.Endpoint
	taskLogEndpoint = genTaskLogEndpoint(svc)
	taskLogEndpoint = chain.ServerFilterChain(taskLogEndpoint)

	var taskDetailEndpoint endpoint.Endpoint
	taskDetailEndpoint = genTaskDetailEndpoint(svc)
	taskDetailEndpoint = chain.ServerFilterChain(taskDetailEndpoint)

	var taskUpdateRemarkEndpoint endpoint.Endpoint
	taskUpdateRemarkEndpoint = genTaskUpdateRemarkEndpoint(svc)
	taskUpdateRemarkEndpoint = chain.ServerFilterChain(taskUpdateRemarkEndpoint)

	var taskAuditEndpoint endpoint.Endpoint
	taskAuditEndpoint = genTaskAuditEndpoint(svc)
	taskAuditEndpoint = chain.ServerFilterChain(taskAuditEndpoint)

	var taskAuditLogEndpoint endpoint.Endpoint
	taskAuditLogEndpoint = genTaskAuditLogEndpoint(svc)
	taskAuditLogEndpoint = chain.ServerFilterChain(taskAuditLogEndpoint)

	var taskDetailNssListEndpoint endpoint.Endpoint
	taskDetailNssListEndpoint = genTaskDetailNssListEndpoint(svc)
	taskDetailNssListEndpoint = chain.ServerFilterChain(taskDetailNssListEndpoint)

	var taskDetailNssAuditEndpoint endpoint.Endpoint
	taskDetailNssAuditEndpoint = genTaskDetailNssAuditEndpoint(svc)
	taskDetailNssAuditEndpoint = chain.ServerFilterChain(taskDetailNssAuditEndpoint)

	var taskDetailNssEntityInfoEndpoint endpoint.Endpoint
	taskDetailNssEntityInfoEndpoint = genTaskDetailNssEntityInfoEndpoint(svc)
	taskDetailNssEntityInfoEndpoint = chain.ServerFilterChain(taskDetailNssEntityInfoEndpoint)

	var taskDetailNssWcResultsEndpoint endpoint.Endpoint
	taskDetailNssWcResultsEndpoint = genTaskDetailNssWcResultsEndpoint(svc)
	taskDetailNssWcResultsEndpoint = chain.ServerFilterChain(taskDetailNssWcResultsEndpoint)

	var taskDetailNssWcProfileEndpoint endpoint.Endpoint
	taskDetailNssWcProfileEndpoint = genTaskDetailNssWcProfileEndpoint(svc)
	taskDetailNssWcProfileEndpoint = chain.ServerFilterChain(taskDetailNssWcProfileEndpoint)

	var taskDetailNssWcResultAuditEndpoint endpoint.Endpoint
	taskDetailNssWcResultAuditEndpoint = genTaskDetailNssWcResultAuditEndpoint(svc)
	taskDetailNssWcResultAuditEndpoint = chain.ServerFilterChain(taskDetailNssWcResultAuditEndpoint)

	var taskDetailNssWcResultsIdsEndpoint endpoint.Endpoint
	taskDetailNssWcResultsIdsEndpoint = genTaskDetailNssWcResultsIdsEndpoint(svc)
	taskDetailNssWcResultsIdsEndpoint = chain.ServerFilterChain(taskDetailNssWcResultsIdsEndpoint)

	var taskDetailCraInfoEndpoint endpoint.Endpoint
	taskDetailCraInfoEndpoint = genTaskDetailCraInfoEndpoint(svc)
	taskDetailCraInfoEndpoint = chain.ServerFilterChain(taskDetailCraInfoEndpoint)

	var taskDetailCraInfoSgEndpoint endpoint.Endpoint
	taskDetailCraInfoSgEndpoint = genTaskDetailCraInfoSgEndpoint(svc)
	taskDetailCraInfoSgEndpoint = chain.ServerFilterChain(taskDetailCraInfoSgEndpoint)

	var eddTaskDataUploadEndpoint endpoint.Endpoint
	eddTaskDataUploadEndpoint = genEddTaskDataUploadEndpoint(svc)
	eddTaskDataUploadEndpoint = chain.ServerFilterChain(eddTaskDataUploadEndpoint)

	var eddTaskDataDeleteEndpoint endpoint.Endpoint
	eddTaskDataDeleteEndpoint = genEddTaskDataDeleteEndpoint(svc)
	eddTaskDataDeleteEndpoint = chain.ServerFilterChain(eddTaskDataDeleteEndpoint)

	var eddTaskDetailEndpoint endpoint.Endpoint
	eddTaskDetailEndpoint = genEddTaskDetailEndpoint(svc)
	eddTaskDetailEndpoint = chain.ServerFilterChain(eddTaskDetailEndpoint)

	var eddTaskAuditEndpoint endpoint.Endpoint
	eddTaskAuditEndpoint = genEddTaskAuditEndpoint(svc)
	eddTaskAuditEndpoint = chain.ServerFilterChain(eddTaskAuditEndpoint)

	return InsDueDiligenceEndpoint{
		SampleEndpoint:                     sampleEndpoint,
		TaskListEndpoint:                   taskListEndpoint,
		ClaimTaskEndpoint:                  claimTaskEndpoint,
		ReleaseTaskEndpoint:                releaseTaskEndpoint,
		TaskTodoEndpoint:                   taskTodoEndpoint,
		CreateTaskManualEndpoint:           createTaskManualEndpoint,
		TaskLogEndpoint:                    taskLogEndpoint,
		TaskDetailEndpoint:                 taskDetailEndpoint,
		TaskUpdateRemarkEndpoint:           taskUpdateRemarkEndpoint,
		TaskAuditEndpoint:                  taskAuditEndpoint,
		TaskAuditLogEndpoint:               taskAuditLogEndpoint,
		TaskDetailNssListEndpoint:          taskDetailNssListEndpoint,
		TaskDetailNssAuditEndpoint:         taskDetailNssAuditEndpoint,
		TaskDetailNssEntityInfoEndpoint:    taskDetailNssEntityInfoEndpoint,
		TaskDetailNssWcResultsEndpoint:     taskDetailNssWcResultsEndpoint,
		TaskDetailNssWcProfileEndpoint:     taskDetailNssWcProfileEndpoint,
		TaskDetailNssWcResultAuditEndpoint: taskDetailNssWcResultAuditEndpoint,
		TaskDetailNssWcResultsIdsEndpoint:  taskDetailNssWcResultsIdsEndpoint,
		TaskDetailCraInfoEndpoint:          taskDetailCraInfoEndpoint,
		TaskDetailCraInfoSgEndpoint:        taskDetailCraInfoSgEndpoint,
		EddTaskDataUploadEndpoint:          eddTaskDataUploadEndpoint,
		EddTaskDataDeleteEndpoint:          eddTaskDataDeleteEndpoint,
		EddTaskDetailEndpoint:              eddTaskDetailEndpoint,
		EddTaskAuditEndpoint:               eddTaskAuditEndpoint,
	}
}

func (s InsDueDiligenceEndpoint) Sample(ctx context.Context, request *pb.SampleReq, response *pb.SampleRsp) error {
	rsp, err := s.SampleEndpoint(ctx, request)
	*response = *(rsp.(*pb.SampleRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskList(ctx context.Context, request *pb.TaskListReq, response *pb.TaskListRsp) error {
	rsp, err := s.TaskListEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskListRsp))
	return err
}

func (s InsDueDiligenceEndpoint) ClaimTask(ctx context.Context, request *pb.ClaimTaskReq, response *pb.DefaultRsp) error {
	rsp, err := s.ClaimTaskEndpoint(ctx, request)
	*response = *(rsp.(*pb.DefaultRsp))
	return err
}

func (s InsDueDiligenceEndpoint) ReleaseTask(ctx context.Context, request *pb.ReleaseTaskReq, response *pb.DefaultRsp) error {
	rsp, err := s.ReleaseTaskEndpoint(ctx, request)
	*response = *(rsp.(*pb.DefaultRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskTodo(ctx context.Context, request *pb.DefaultReq, response *pb.TaskTodoRsp) error {
	rsp, err := s.TaskTodoEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskTodoRsp))
	return err
}

func (s InsDueDiligenceEndpoint) CreateTaskManual(ctx context.Context, request *pb.CreateTaskManualReq, response *pb.CreateTaskManualRsp) error {
	rsp, err := s.CreateTaskManualEndpoint(ctx, request)
	*response = *(rsp.(*pb.CreateTaskManualRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskLog(ctx context.Context, request *pb.TaskLogReq, response *pb.TaskLogRsp) error {
	rsp, err := s.TaskLogEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskLogRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetail(ctx context.Context, request *pb.TaskDetailReq, response *pb.TaskDetailRsp) error {
	rsp, err := s.TaskDetailEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskUpdateRemark(ctx context.Context, request *pb.TaskUpdateRemarkReq, response *pb.DefaultRsp) error {
	rsp, err := s.TaskUpdateRemarkEndpoint(ctx, request)
	*response = *(rsp.(*pb.DefaultRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskAudit(ctx context.Context, request *pb.TaskAuditReq, response *pb.DefaultRsp) error {
	rsp, err := s.TaskAuditEndpoint(ctx, request)
	*response = *(rsp.(*pb.DefaultRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskAuditLog(ctx context.Context, request *pb.TaskAuditLogReq, response *pb.TaskAuditLogRsp) error {
	rsp, err := s.TaskAuditLogEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskAuditLogRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssList(ctx context.Context, request *pb.TaskDetailNssListReq, response *pb.TaskDetailNssListRsp) error {
	rsp, err := s.TaskDetailNssListEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailNssListRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssAudit(ctx context.Context, request *pb.TaskDetailNssAuditReq, response *pb.DefaultRsp) error {
	rsp, err := s.TaskDetailNssAuditEndpoint(ctx, request)
	*response = *(rsp.(*pb.DefaultRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssEntityInfo(ctx context.Context, request *pb.TaskDetailNssEntityInfoReq, response *pb.TaskDetailNssEntityInfoRsp) error {
	rsp, err := s.TaskDetailNssEntityInfoEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailNssEntityInfoRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssWcResults(ctx context.Context, request *pb.TaskDetailNssWcResultsReq, response *pb.TaskDetailNssWcResultsRsp) error {
	rsp, err := s.TaskDetailNssWcResultsEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailNssWcResultsRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssWcProfile(ctx context.Context, request *pb.TaskDetailNssWcProfileReq, response *pb.TaskDetailNssWcProfileRsp) error {
	rsp, err := s.TaskDetailNssWcProfileEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailNssWcProfileRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssWcResultAudit(ctx context.Context, request *pb.TaskDetailNssWcResultAuditReq, response *pb.DefaultRsp) error {
	rsp, err := s.TaskDetailNssWcResultAuditEndpoint(ctx, request)
	*response = *(rsp.(*pb.DefaultRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailNssWcResultsIds(ctx context.Context, request *pb.TaskDetailNssWcResultsIdsReq, response *pb.TaskDetailNssWcResultsIdsRsp) error {
	rsp, err := s.TaskDetailNssWcResultsIdsEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailNssWcResultsIdsRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailCraInfo(ctx context.Context, request *pb.TaskDetailCraInfoReq, response *pb.TaskDetailCraInfoRsp) error {
	rsp, err := s.TaskDetailCraInfoEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailCraInfoRsp))
	return err
}

func (s InsDueDiligenceEndpoint) TaskDetailCraInfoSg(ctx context.Context, request *pb.TaskDetailCraInfoReq, response *pb.TaskDetailCraInfoSgRsp) error {
	rsp, err := s.TaskDetailCraInfoSgEndpoint(ctx, request)
	*response = *(rsp.(*pb.TaskDetailCraInfoSgRsp))
	return err
}

func (s InsDueDiligenceEndpoint) EddTaskDataUpload(ctx context.Context, request *pb.EddTaskDataUploadReq, response *pb.EddTaskDataUploadRsp) error {
	rsp, err := s.EddTaskDataUploadEndpoint(ctx, request)
	*response = *(rsp.(*pb.EddTaskDataUploadRsp))
	return err
}

func (s InsDueDiligenceEndpoint) EddTaskDataDelete(ctx context.Context, request *pb.EddTaskDataDeleteReq, response *pb.EmptyRsp) error {
	rsp, err := s.EddTaskDataDeleteEndpoint(ctx, request)
	*response = *(rsp.(*pb.EmptyRsp))
	return err
}

func (s InsDueDiligenceEndpoint) EddTaskDetail(ctx context.Context, request *pb.EddTaskDetailReq, response *pb.EddTaskDetailRsp) error {
	rsp, err := s.EddTaskDetailEndpoint(ctx, request)
	*response = *(rsp.(*pb.EddTaskDetailRsp))
	return err
}

func (s InsDueDiligenceEndpoint) EddTaskAudit(ctx context.Context, request *pb.EddTaskAuditReq, response *pb.EmptyRsp) error {
	rsp, err := s.EddTaskAuditEndpoint(ctx, request)
	*response = *(rsp.(*pb.EmptyRsp))
	return err
}

func genSampleEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.SampleReq)
		rsp := &pb.SampleRsp{}
		err = service.Sample(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskListEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskListReq)
		rsp := &pb.TaskListRsp{}
		err = service.TaskList(ctx, req, rsp)
		return rsp, err
	}
}

func genClaimTaskEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.ClaimTaskReq)
		rsp := &pb.DefaultRsp{}
		err = service.ClaimTask(ctx, req, rsp)
		return rsp, err
	}
}

func genReleaseTaskEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.ReleaseTaskReq)
		rsp := &pb.DefaultRsp{}
		err = service.ReleaseTask(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskTodoEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.DefaultReq)
		rsp := &pb.TaskTodoRsp{}
		err = service.TaskTodo(ctx, req, rsp)
		return rsp, err
	}
}

func genCreateTaskManualEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.CreateTaskManualReq)
		rsp := &pb.CreateTaskManualRsp{}
		err = service.CreateTaskManual(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskLogEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskLogReq)
		rsp := &pb.TaskLogRsp{}
		err = service.TaskLog(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailReq)
		rsp := &pb.TaskDetailRsp{}
		err = service.TaskDetail(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskUpdateRemarkEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskUpdateRemarkReq)
		rsp := &pb.DefaultRsp{}
		err = service.TaskUpdateRemark(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskAuditEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskAuditReq)
		rsp := &pb.DefaultRsp{}
		err = service.TaskAudit(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskAuditLogEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskAuditLogReq)
		rsp := &pb.TaskAuditLogRsp{}
		err = service.TaskAuditLog(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssListEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssListReq)
		rsp := &pb.TaskDetailNssListRsp{}
		err = service.TaskDetailNssList(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssAuditEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssAuditReq)
		rsp := &pb.DefaultRsp{}
		err = service.TaskDetailNssAudit(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssEntityInfoEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssEntityInfoReq)
		rsp := &pb.TaskDetailNssEntityInfoRsp{}
		err = service.TaskDetailNssEntityInfo(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssWcResultsEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssWcResultsReq)
		rsp := &pb.TaskDetailNssWcResultsRsp{}
		err = service.TaskDetailNssWcResults(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssWcProfileEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssWcProfileReq)
		rsp := &pb.TaskDetailNssWcProfileRsp{}
		err = service.TaskDetailNssWcProfile(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssWcResultAuditEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssWcResultAuditReq)
		rsp := &pb.DefaultRsp{}
		err = service.TaskDetailNssWcResultAudit(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailNssWcResultsIdsEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailNssWcResultsIdsReq)
		rsp := &pb.TaskDetailNssWcResultsIdsRsp{}
		err = service.TaskDetailNssWcResultsIds(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailCraInfoEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailCraInfoReq)
		rsp := &pb.TaskDetailCraInfoRsp{}
		err = service.TaskDetailCraInfo(ctx, req, rsp)
		return rsp, err
	}
}

func genTaskDetailCraInfoSgEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.TaskDetailCraInfoReq)
		rsp := &pb.TaskDetailCraInfoSgRsp{}
		err = service.TaskDetailCraInfoSg(ctx, req, rsp)
		return rsp, err
	}
}

func genEddTaskDataUploadEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.EddTaskDataUploadReq)
		rsp := &pb.EddTaskDataUploadRsp{}
		err = service.EddTaskDataUpload(ctx, req, rsp)
		return rsp, err
	}
}

func genEddTaskDataDeleteEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.EddTaskDataDeleteReq)
		rsp := &pb.EmptyRsp{}
		err = service.EddTaskDataDelete(ctx, req, rsp)
		return rsp, err
	}
}

func genEddTaskDetailEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.EddTaskDetailReq)
		rsp := &pb.EddTaskDetailRsp{}
		err = service.EddTaskDetail(ctx, req, rsp)
		return rsp, err
	}
}

func genEddTaskAuditEndpoint(service service.InsDueDiligence) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(*pb.EddTaskAuditReq)
		rsp := &pb.EmptyRsp{}
		err = service.EddTaskAudit(ctx, req, rsp)
		return rsp, err
	}
}
