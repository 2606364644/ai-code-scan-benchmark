

package ins_due_diligence

import (
	context "context"
	proto "github.com/golang/protobuf/proto"
	_ "gitlab.futunn.com/golang/srpc"
	registry "gitlab.futunn.com/infra/frpc/pkg/server/registry"
	xrpc "gitlab.futunn.com/infra/frpc/pkg/server/xrpc"
	_ "gitlab.futunn.com/infra/template/protoc-gen-validate/validate"
	_ "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/pb/ins_due_diligence_enum_pb"
	pb "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/pb/ins_due_diligence_pb"
	service "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/service/ins_due_diligence"
)

var _ = pb.PH

const _ = proto.ProtoPackageIsVersion3

func init() {
	registry.RegisterByProto(NewInsDueDiligenceTransport(NewInsDueDiligenceEndpoint(service.NewInsDueDiligence())), pb.GenServiceDescriptor_a8c1bbdd420f61e2())
}

type insDueDiligence struct {
	sample                     xrpc.Handler
	taskList                   xrpc.Handler
	claimTask                  xrpc.Handler
	releaseTask                xrpc.Handler
	taskTodo                   xrpc.Handler
	createTaskManual           xrpc.Handler
	taskLog                    xrpc.Handler
	taskDetail                 xrpc.Handler
	taskUpdateRemark           xrpc.Handler
	taskAudit                  xrpc.Handler
	taskAuditLog               xrpc.Handler
	taskDetailNssList          xrpc.Handler
	taskDetailNssAudit         xrpc.Handler
	taskDetailNssEntityInfo    xrpc.Handler
	taskDetailNssWcResults     xrpc.Handler
	taskDetailNssWcProfile     xrpc.Handler
	taskDetailNssWcResultAudit xrpc.Handler
	taskDetailNssWcResultsIds  xrpc.Handler
	taskDetailCraInfo          xrpc.Handler
	taskDetailCraInfoSg        xrpc.Handler
	eddTaskDataUpload          xrpc.Handler
	eddTaskDataDelete          xrpc.Handler
	eddTaskDetail              xrpc.Handler
	eddTaskAudit               xrpc.Handler
}

func NewInsDueDiligenceTransport(set InsDueDiligenceEndpoint) service.InsDueDiligence {
	return &insDueDiligence{
		sample:                     xrpc.NewXServer(set.SampleEndpoint),
		taskList:                   xrpc.NewXServer(set.TaskListEndpoint),
		claimTask:                  xrpc.NewXServer(set.ClaimTaskEndpoint),
		releaseTask:                xrpc.NewXServer(set.ReleaseTaskEndpoint),
		taskTodo:                   xrpc.NewXServer(set.TaskTodoEndpoint),
		createTaskManual:           xrpc.NewXServer(set.CreateTaskManualEndpoint),
		taskLog:                    xrpc.NewXServer(set.TaskLogEndpoint),
		taskDetail:                 xrpc.NewXServer(set.TaskDetailEndpoint),
		taskUpdateRemark:           xrpc.NewXServer(set.TaskUpdateRemarkEndpoint),
		taskAudit:                  xrpc.NewXServer(set.TaskAuditEndpoint),
		taskAuditLog:               xrpc.NewXServer(set.TaskAuditLogEndpoint),
		taskDetailNssList:          xrpc.NewXServer(set.TaskDetailNssListEndpoint),
		taskDetailNssAudit:         xrpc.NewXServer(set.TaskDetailNssAuditEndpoint),
		taskDetailNssEntityInfo:    xrpc.NewXServer(set.TaskDetailNssEntityInfoEndpoint),
		taskDetailNssWcResults:     xrpc.NewXServer(set.TaskDetailNssWcResultsEndpoint),
		taskDetailNssWcProfile:     xrpc.NewXServer(set.TaskDetailNssWcProfileEndpoint),
		taskDetailNssWcResultAudit: xrpc.NewXServer(set.TaskDetailNssWcResultAuditEndpoint),
		taskDetailNssWcResultsIds:  xrpc.NewXServer(set.TaskDetailNssWcResultsIdsEndpoint),
		taskDetailCraInfo:          xrpc.NewXServer(set.TaskDetailCraInfoEndpoint),
		taskDetailCraInfoSg:        xrpc.NewXServer(set.TaskDetailCraInfoSgEndpoint),
		eddTaskDataUpload:          xrpc.NewXServer(set.EddTaskDataUploadEndpoint),
		eddTaskDataDelete:          xrpc.NewXServer(set.EddTaskDataDeleteEndpoint),
		eddTaskDetail:              xrpc.NewXServer(set.EddTaskDetailEndpoint),
		eddTaskAudit:               xrpc.NewXServer(set.EddTaskAuditEndpoint),
	}
}

func (e insDueDiligence) Sample(ctx context.Context, request *pb.SampleReq, response *pb.SampleRsp) error {
	rsp, err := e.sample.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.SampleRsp))
	}
	return err
}

func (e insDueDiligence) TaskList(ctx context.Context, request *pb.TaskListReq, response *pb.TaskListRsp) error {
	rsp, err := e.taskList.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskListRsp))
	}
	return err
}

func (e insDueDiligence) ClaimTask(ctx context.Context, request *pb.ClaimTaskReq, response *pb.DefaultRsp) error {
	rsp, err := e.claimTask.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.DefaultRsp))
	}
	return err
}

func (e insDueDiligence) ReleaseTask(ctx context.Context, request *pb.ReleaseTaskReq, response *pb.DefaultRsp) error {
	rsp, err := e.releaseTask.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.DefaultRsp))
	}
	return err
}

func (e insDueDiligence) TaskTodo(ctx context.Context, request *pb.DefaultReq, response *pb.TaskTodoRsp) error {
	rsp, err := e.taskTodo.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskTodoRsp))
	}
	return err
}

func (e insDueDiligence) CreateTaskManual(ctx context.Context, request *pb.CreateTaskManualReq, response *pb.CreateTaskManualRsp) error {
	rsp, err := e.createTaskManual.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.CreateTaskManualRsp))
	}
	return err
}

func (e insDueDiligence) TaskLog(ctx context.Context, request *pb.TaskLogReq, response *pb.TaskLogRsp) error {
	rsp, err := e.taskLog.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskLogRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetail(ctx context.Context, request *pb.TaskDetailReq, response *pb.TaskDetailRsp) error {
	rsp, err := e.taskDetail.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailRsp))
	}
	return err
}

func (e insDueDiligence) TaskUpdateRemark(ctx context.Context, request *pb.TaskUpdateRemarkReq, response *pb.DefaultRsp) error {
	rsp, err := e.taskUpdateRemark.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.DefaultRsp))
	}
	return err
}

func (e insDueDiligence) TaskAudit(ctx context.Context, request *pb.TaskAuditReq, response *pb.DefaultRsp) error {
	rsp, err := e.taskAudit.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.DefaultRsp))
	}
	return err
}

func (e insDueDiligence) TaskAuditLog(ctx context.Context, request *pb.TaskAuditLogReq, response *pb.TaskAuditLogRsp) error {
	rsp, err := e.taskAuditLog.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskAuditLogRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssList(ctx context.Context, request *pb.TaskDetailNssListReq, response *pb.TaskDetailNssListRsp) error {
	rsp, err := e.taskDetailNssList.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailNssListRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssAudit(ctx context.Context, request *pb.TaskDetailNssAuditReq, response *pb.DefaultRsp) error {
	rsp, err := e.taskDetailNssAudit.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.DefaultRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssEntityInfo(ctx context.Context, request *pb.TaskDetailNssEntityInfoReq, response *pb.TaskDetailNssEntityInfoRsp) error {
	rsp, err := e.taskDetailNssEntityInfo.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailNssEntityInfoRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssWcResults(ctx context.Context, request *pb.TaskDetailNssWcResultsReq, response *pb.TaskDetailNssWcResultsRsp) error {
	rsp, err := e.taskDetailNssWcResults.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailNssWcResultsRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssWcProfile(ctx context.Context, request *pb.TaskDetailNssWcProfileReq, response *pb.TaskDetailNssWcProfileRsp) error {
	rsp, err := e.taskDetailNssWcProfile.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailNssWcProfileRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssWcResultAudit(ctx context.Context, request *pb.TaskDetailNssWcResultAuditReq, response *pb.DefaultRsp) error {
	rsp, err := e.taskDetailNssWcResultAudit.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.DefaultRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailNssWcResultsIds(ctx context.Context, request *pb.TaskDetailNssWcResultsIdsReq, response *pb.TaskDetailNssWcResultsIdsRsp) error {
	rsp, err := e.taskDetailNssWcResultsIds.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailNssWcResultsIdsRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailCraInfo(ctx context.Context, request *pb.TaskDetailCraInfoReq, response *pb.TaskDetailCraInfoRsp) error {
	rsp, err := e.taskDetailCraInfo.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailCraInfoRsp))
	}
	return err
}

func (e insDueDiligence) TaskDetailCraInfoSg(ctx context.Context, request *pb.TaskDetailCraInfoReq, response *pb.TaskDetailCraInfoSgRsp) error {
	rsp, err := e.taskDetailCraInfoSg.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.TaskDetailCraInfoSgRsp))
	}
	return err
}

func (e insDueDiligence) EddTaskDataUpload(ctx context.Context, request *pb.EddTaskDataUploadReq, response *pb.EddTaskDataUploadRsp) error {
	rsp, err := e.eddTaskDataUpload.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.EddTaskDataUploadRsp))
	}
	return err
}

func (e insDueDiligence) EddTaskDataDelete(ctx context.Context, request *pb.EddTaskDataDeleteReq, response *pb.EmptyRsp) error {
	rsp, err := e.eddTaskDataDelete.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.EmptyRsp))
	}
	return err
}

func (e insDueDiligence) EddTaskDetail(ctx context.Context, request *pb.EddTaskDetailReq, response *pb.EddTaskDetailRsp) error {
	rsp, err := e.eddTaskDetail.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.EddTaskDetailRsp))
	}
	return err
}

func (e insDueDiligence) EddTaskAudit(ctx context.Context, request *pb.EddTaskAuditReq, response *pb.EmptyRsp) error {
	rsp, err := e.eddTaskAudit.ServeRPCX(ctx, request)
	if rsp != nil {
		*response = *(rsp.(*pb.EmptyRsp))
	}
	return err
}
