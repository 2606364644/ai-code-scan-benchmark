package ins_due_diligence

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gitlab.futunn.com/esop-golang/translator/pkg/i18n"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/env"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/str"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/utils"

	"github.com/golang/protobuf/proto"
	"gitlab.futunn.com/golang/fmonitor/pkg/metric"
	"gitlab.futunn.com/golang/fmonitor/pkg/metric/label"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/business"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/enum"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/errors"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/log"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/slice"
	db_model "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/db/ins_due_diligence"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/dto"
	pb "gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/pb/ins_due_diligence_pb"
)

func (e insDueDiligenceImpl) TaskDetailNssList(ctx context.Context, request *pb.TaskDetailNssListReq, response *pb.TaskDetailNssListRsp) (err error) {
	log.Info(ctx, "[insDueDiligenceImpl]TaskDetailNssList开始", log.Any("req", request))
	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}
	var list []*dto.NssTaskView
	if list, err = bus.NssListView(ctx, uint32(request.GetTaskId())); err != nil {
		return
	}
	listPb := make([]*pb.TaskDetailNssListRsp_Item, 0, len(list))
	for _, item := range list {
		itemPb := &pb.TaskDetailNssListRsp_Item{
			NssTaskId:   proto.Int64(int64(item.Id)),
			EntityType:  proto.String(item.EntityType),
			Relation:    proto.String(item.Relation),
			Region:      proto.String(item.Region),
			Gender:      proto.String(item.Gender),
			Birthday:    proto.String(item.Birthday),
			MatchResult: proto.String(item.MatchResult),
			AuditName:   proto.String(item.AuditName),
			AuditDate:   proto.String(item.AuditDate),
			CreateDate:  proto.String(item.CreateDate),
			Cid:         proto.Int64(int64(item.Cid)),
			OwnerType:   proto.Int64(item.OwnerType),
			NameCn:      proto.String(item.NameCn),
			NameUs:      proto.String(item.NameUs),
			MarkStatus:  proto.Int32(item.MarkStatus),
			MatchTypes:  item.MatchTypes,
		}
		listPb = append(listPb, itemPb)
	}
	response.SetList(listPb)
	return
}

func getNssMarkParam(ctx context.Context, id uint32, matchStatus string, highRiskType []int32, matchResult string) (markInfo *dto.MarkNssTask, err error) {
	operator := dto.GetOperatorFromCtx(ctx)
	markInfo = &dto.MarkNssTask{
		Id:          id,
		MatchStatus: matchStatus,
		AuditId:     uint32(operator.Id),
		AuditName:   operator.Name,
		AuditTime:   uint32(time.Now().Unix()),
	}
	switch matchStatus {
	case enum.NssMatchStatusHighRisk:
		if len(highRiskType) == 0 {
			log.Error(ctx, " HIGH_RISK: must set high_risk_type", log.Any("highRiskType", highRiskType))
			return nil, errors.NssTaskMarkParamsErr
		}
		markInfo.HighRiskType = dto.GetNssRiskTypeNum(highRiskType)
	case enum.NssMatchStatusOther:
		if matchResult == "" {
			log.Error(ctx, " OTHER: must set match_result", log.Any("matchResult", matchResult))
			return nil, errors.NssTaskMarkParamsErr
		}
		markInfo.MatchResult = matchResult
	case enum.NssMatchStatusNoMatch:
		markInfo.MatchResult = enum.NssMatchResultNoMatch
	default:
		log.Error(ctx, "Invalid match status", log.Any("matchStatus", matchStatus))
		return nil, errors.NssTaskMarkParamsErr
	}
	return markInfo, nil
}

func (e insDueDiligenceImpl) TaskDetailNssAudit(ctx context.Context, request *pb.TaskDetailNssAuditReq, response *pb.DefaultRsp) (err error) {
	log.Info(ctx, "[insDueDiligenceImpl]TaskDetailNssAudit开始", log.Any("req", request))
	if request.GetId() == 0 {
		log.Error(ctx, "TaskDetailNssAudit: id is required", log.Any("request", request.String()))
		return errors.NssTaskMarkParamsErr
	}

	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}
	mark, err := getNssMarkParam(ctx, uint32(request.GetId()), request.GetStatus(), request.GetHighRiskType(), request.GetMatchResult())
	if err != nil {
		log.Error(ctx, "getNssMarkParam error", log.ErrorField(err), log.Any("request", request.String()))
		metric.EventsTotal.WithLabels(label.EventName, "生成NSS审批参数失败", label.EventLevel, "alert").Inc()
		return err
	}
	if err = bus.MarkNssTask(ctx, mark); err != nil {
		if errors.Is(err, errors.NssTaskMarkTaskErr) {
			log.Info(ctx, "TaskDetailNssAudit user error", log.ErrorField(err), log.Any("mark", mark), log.Any("request", request.String()))
			return err
		}
		log.Error(ctx, "MarkNssTask error", log.ErrorField(err), log.Any("mark", mark), log.Any("request", request.String()))
		metric.EventsTotal.WithLabels(label.EventName, "NSS审批失败", label.EventLevel, "alert").Inc()
		return err
	}
	return nil
}

func (e insDueDiligenceImpl) TaskDetailNssEntityInfo(ctx context.Context, request *pb.TaskDetailNssEntityInfoReq, response *pb.TaskDetailNssEntityInfoRsp) (err error) {
	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}
	var entityInfo *dto.NssTaskEntityInfo
	if entityInfo, err = bus.GetEntityInfo(ctx, request.GetId()); err != nil {
		return
	}
	response.SetId(entityInfo.Id)
	response.SetEntityType(entityInfo.EntityTypeText)
	response.SetEntityTypeInt(int32(entityInfo.EntityType))
	response.SetRegion(entityInfo.RegionText)
	response.SetGender(entityInfo.GenderText)
	response.SetBirthday(entityInfo.Birthday)
	response.SetCid(entityInfo.Cid)
	response.SetResidenceCountry(entityInfo.ResidenceCountryText)
	response.SetNameCn(entityInfo.NameCn)
	response.SetNameUs(entityInfo.NameUs)
	response.SetCnCaseId(entityInfo.CnCaseSystemId)
	response.SetUsCaseId(entityInfo.UsCaseSystemId)
	if env.IsSg() {
		response.SetAliasName(str.FormatEmpty(entityInfo.NameCn))
		response.SetIncorporationNum(str.FormatEmpty(entityInfo.IncorporationNum))
	}
	return
}

func (e insDueDiligenceImpl) TaskDetailNssWcResults(ctx context.Context, request *pb.TaskDetailNssWcResultsReq, response *pb.TaskDetailNssWcResultsRsp) (err error) {
	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}

	cond := &dto.NssTaskDetailListQuery{
		PageNum:       request.GetPageNum(),
		PageSize:      request.GetPageSize(),
		NssTaskId:     request.GetParams().GetNssTaskId(),
		MatchStatus:   request.GetParams().GetMatchStatus(),
		MatchType:     request.GetParams().GetMatchType(),
		MatchStrength: request.GetParams().GetMatchStrength(),
		ProfileStatus: request.GetParams().GetProfileStatus(),

		OrderBy: slice.ImplodeWithComma([]string{
			`case is_matched when "HIT" then 2 else 1 end desc`,
			`case match_status when "HIT" then 3 when "SUSPECTED" then 2 else 1 end desc`,
			`case match_strength when "EXACT" then 5 when "STRONG" then 4 when "MEDIUM" then 3 when "WEAK" then 2 else 1  end desc`,
			`profile_id asc`,
		}),
	}
	var (
		list []*db_model.NssTaskDetail
		page *dto.Page
	)
	if list, page, err = bus.NssWcResults(ctx, cond); err != nil {
		return
	}
	response.Page = e.formatPageItem(ctx, page)
	if len(list) == 0 {
		return
	}

	var entityInfo *dto.NssTaskEntityInfo
	if entityInfo, err = bus.GetEntityInfo(ctx, cond.NssTaskId); err != nil {
		return
	}

	var item *pb.TaskDetailNssWcResultsRsp_Item
	for _, v := range list {
		if item, err = e.formatWcResult(ctx, entityInfo, v); err != nil {
			return err
		}
		response.List = append(response.List, item)
	}
	return
}

func (e insDueDiligenceImpl) TaskDetailNssWcProfile(ctx context.Context, request *pb.TaskDetailNssWcProfileReq, response *pb.TaskDetailNssWcProfileRsp) (err error) {
	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}
	detail, caseResult, profile, err := bus.NssWcProfile(ctx, request.GetNssTaskId(), request.GetNssTaskDetailId())
	if err != nil {
		return
	}

	response.SetMainPerson(e.formatWcProfileMainPerson(ctx, caseResult, profile))

	response.SetMainCompany(e.formatWcProfileMainCompany(ctx, caseResult, profile))

	response.SetMore(e.formatWcProfileMore(ctx, profile))

	response.SetNames(e.formatWcProfileAliasName(ctx, profile))

	response.SetKeywords(e.formatWcProfileKeywords(ctx, profile))

	response.SetAssociates(e.formatWcProfileAssociates(ctx, profile))

	response.SetSources(e.formatWcProfileSources(ctx, profile))
	response.SetProfileId(detail.ProfileId)
	response.SetMatchStatus(detail.MatchStatus)
	response.SetAuditName(str.FormatSysName(ctx, str.FormatEmpty(detail.AuditName)))
	response.SetAuditTime(utils.FormatTime(detail.AuditTime))
	return
}

func (e insDueDiligenceImpl) TaskDetailNssWcResultAudit(ctx context.Context, request *pb.TaskDetailNssWcResultAuditReq, response *pb.DefaultRsp) (err error) {
	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}
	cond := &dto.NssTaskDetailListQuery{
		NssTaskId:     request.GetParams().GetNssTaskId(),
		MatchStatus:   request.GetParams().GetMatchStatus(),
		MatchType:     request.GetParams().GetMatchType(),
		MatchStrength: request.GetParams().GetMatchStrength(),
		ProfileStatus: request.GetParams().GetProfileStatus(),
		SelectScope: &dto.SelectScope{
			SelectType:  request.GetSelectScope().GetSelectType(),
			Ids:         request.GetSelectScope().GetIds(),
			UnselectIds: request.GetSelectScope().GetUnselectIds(),
			Total:       request.GetSelectScope().GetTotal(),
		},
	}

	if env.IsSg() && len(cond.SelectScope.Ids) == 1 && cond.SelectScope.SelectType == enum.SelectTypeIds && cond.SelectScope.Total == 1 {
		cond.MatchStatus = nil
	}
	if err = bus.AuditNssWcResult(ctx, cond, request.GetMatchStatus(), request.GetReason()); err != nil {
		return
	}
	return
}

func (e insDueDiligenceImpl) formatWcResult(ctx context.Context, entityInfo *dto.NssTaskEntityInfo, nssTaskDetail *db_model.NssTaskDetail) (item *pb.TaskDetailNssWcResultsRsp_Item, err error) {
	caseResult := &dto.CaseResult{}
	if err = json.Unmarshal([]byte(nssTaskDetail.ResultData), caseResult); err != nil {
		log.ErrorWithReport(ctx, "解析nssTaskDetail.ResultData失败", log.Any("id", nssTaskDetail.Id), log.ErrorField(err))
		return
	}
	var matchedRegion, matchedResidenceCountry string
	if entityInfo.EntityType == enum.EntityTypeRelationPerson {
		matchedRegion = dto.GetCountryText(caseResult, enum.WcCountryLinksTypeNationality)
		matchedResidenceCountry = dto.GetCountryText(caseResult, enum.WcCountryLinksTypeLocation)
	} else {
		matchedRegion = dto.GetCountryText(caseResult, enum.WcCountryLinksTypeRegisteredin)
	}
	identityDocuments := make([]*pb.TaskDetailNssWcResultsRsp_Item_IdentityDocument, 0, len(caseResult.IdentityDocuments))
	for _, v := range caseResult.IdentityDocuments {
		identityDocuments = append(identityDocuments, &pb.TaskDetailNssWcResultsRsp_Item_IdentityDocument{
			Number: proto.String(v.Number),
			Type:   proto.String(v.Type),
		})
	}
	item = &pb.TaskDetailNssWcResultsRsp_Item{
		NssTaskDetailId:         proto.Int64(int64(nssTaskDetail.Id)),
		EntityType:              proto.Int32(int32(entityInfo.EntityType)),
		IsMatched:               proto.String(nssTaskDetail.IsMatched),
		MatchStatus:             proto.String(nssTaskDetail.MatchStatus),
		Reason:                  proto.String(nssTaskDetail.Reason),
		MatchType:               dto.GetMatchTypeNames(nssTaskDetail.MatchType),
		MatchStrength:           proto.String(caseResult.MatchStrength),
		ProfileId:               proto.String(nssTaskDetail.ProfileId),
		ProfileStatus:           proto.String(nssTaskDetail.ProfileStatus),
		MatchedName:             proto.String(caseResult.PrimaryName),
		MatchedAlias:            proto.String(caseResult.MatchedTerm),
		MatchedGender:           proto.String(caseResult.Gender),
		MatchedBirthday:         proto.String(strings.ReplaceAll(dto.GetBirthDate(caseResult), "-", "/")),
		MatchedRegion:           proto.String(matchedRegion),
		MatchedResidenceCountry: proto.String(matchedResidenceCountry),
		IdentityDocuments:       identityDocuments,
		Category:                proto.String(caseResult.Category),
		AuditTime:               proto.String(utils.FormatTime(nssTaskDetail.AuditTime)),
		AuditName:               proto.String(i18n.TransByZhCN(ctx, str.FormatEmpty(nssTaskDetail.AuditName))),
	}
	return
}

func (e insDueDiligenceImpl) formatWcProfileMainPerson(ctx context.Context, caseResult *dto.CaseResult, profile *dto.ProfileInfo) (main *pb.TaskDetailNssWcProfileRsp_MainPerson) {

	main = &pb.TaskDetailNssWcProfileRsp_MainPerson{
		Id:       proto.String(caseResult.ReferenceId),
		Name:     proto.String(caseResult.PrimaryName),
		Gender:   proto.String(caseResult.Gender),
		Birthday: proto.String(str.FormatEmpty(strings.ReplaceAll(dto.GetBirthDate(caseResult), "-", "/"))),
		Nation:   proto.String(str.FormatEmpty(dto.GetCountryText(caseResult, enum.WcCountryLinksTypeNationality))),
		Category: proto.String(str.FormatEmpty(profile.Category)),
	}

	addresses := make([]*pb.TaskDetailNssWcProfileRsp_MainPerson_Addresses, 0)
	if len(profile.Addresses) > 0 {
		for _, item := range profile.Addresses {
			country := &pb.TaskDetailNssWcProfileRsp_MainPerson_Addresses_Country{
				Name: proto.String(item.Country.Name),
				Code: proto.String(item.Country.Code),
			}
			addresses = append(addresses, &pb.TaskDetailNssWcProfileRsp_MainPerson_Addresses{
				City:     proto.String(item.City),
				PostCode: proto.String(item.PostCode),
				Region:   proto.String(item.Region),
				Street:   proto.String(item.Street),
				Country:  country,
			})
		}
	}
	main.Addresses = addresses

	identityDocuments := make([]*pb.TaskDetailNssWcProfileRsp_MainPerson_IdentityDocument, 0)
	if len(profile.IdentityDocuments) > 0 {
		for _, item := range profile.IdentityDocuments {
			identityDocuments = append(identityDocuments, &pb.TaskDetailNssWcProfileRsp_MainPerson_IdentityDocument{
				Number: proto.String(item.Number),
				Type:   proto.String(item.Type),
			})
		}
	}
	main.IdentityDocuments = identityDocuments

	roles := make([]*pb.TaskDetailNssWcProfileRsp_MainPerson_Role, 0)
	if len(profile.Roles) > 0 {
		for _, item := range profile.Roles {
			roles = append(roles, &pb.TaskDetailNssWcProfileRsp_MainPerson_Role{
				Title: proto.String(item.Title),
				Type:  proto.String(item.Type),
			})
		}
	}
	main.Roles = roles
	return
}

func (e insDueDiligenceImpl) formatWcProfileMainCompany(ctx context.Context, caseResult *dto.CaseResult, profile *dto.ProfileInfo) (main *pb.TaskDetailNssWcProfileRsp_MainCompany) {

	main = &pb.TaskDetailNssWcProfileRsp_MainCompany{
		Id:               proto.String(caseResult.ReferenceId),
		Name:             proto.String(caseResult.PrimaryName),
		Category:         proto.String(str.FormatEmpty(profile.Category)),
		SubCategory:      proto.String(str.FormatEmpty(profile.SubCategory)),
		ResidencyCountry: proto.String(str.FormatEmpty(dto.GetCountryText(caseResult, enum.WcCountryLinksTypeRegisteredin))),
	}

	var (
		err                    error
		createTime, modifyTime time.Time
	)
	if createTime, err = time.Parse(time.RFC3339, profile.CreationDate); err != nil {
		log.WarnWithReport(ctx, "解析profile.CreationDate失败", log.Any("profile.CreationDate", profile.CreationDate), log.ErrorField(err))
	}
	if modifyTime, err = time.Parse(time.RFC3339, profile.ModificationDate); err != nil {
		log.WarnWithReport(ctx, "解析profile.ModificationDate失败", log.Any("profile.ModificationDate", profile.ModificationDate), log.ErrorField(err))
	}
	main.SetUpdateInfo(&pb.TaskDetailNssWcProfileRsp_MainCompany_UpdateInfo{
		UpdateCategory: proto.String(profile.UpdateCategory),
		CreateDate:     proto.String(createTime.Format(enum.LayoutYmdStr)),
		UpdateDate:     proto.String(modifyTime.Format(enum.LayoutYmdStr)),
	})
	return
}

func (e insDueDiligenceImpl) formatWcProfileMore(ctx context.Context, profile *dto.ProfileInfo) (more []*pb.TaskDetailNssWcProfileRsp_More) {
	more = make([]*pb.TaskDetailNssWcProfileRsp_More, 0)
	if len(profile.Details) > 0 {
		for _, item := range profile.Details {
			more = append(more, &pb.TaskDetailNssWcProfileRsp_More{
				Title: proto.String(item.Title),
				Text:  proto.String(item.Text),
			})
		}
	}
	return
}

func (e insDueDiligenceImpl) formatWcProfileAliasName(ctx context.Context, profile *dto.ProfileInfo) (aliasName []*pb.TaskDetailNssWcProfileRsp_AliasName) {
	aliasName = make([]*pb.TaskDetailNssWcProfileRsp_AliasName, 0)
	if len(profile.Names) > 0 {
		for _, item := range profile.Names {
			aliasName = append(aliasName, &pb.TaskDetailNssWcProfileRsp_AliasName{
				FullName: proto.String(item.FullName),
			})
		}
	}
	return
}

func (e insDueDiligenceImpl) formatWcProfileKeywords(ctx context.Context, profile *dto.ProfileInfo) (keywords []*pb.TaskDetailNssWcProfileRsp_KeywordItem) {
	keywords = make([]*pb.TaskDetailNssWcProfileRsp_KeywordItem, 0)
	if len(profile.Sources) > 0 {
		for _, item := range profile.Sources {
			keywords = append(keywords, &pb.TaskDetailNssWcProfileRsp_KeywordItem{
				Abbreviation: proto.String(item.Abbreviation),
				Name:         proto.String(item.Name),
			})
		}
	}
	return
}

func (e insDueDiligenceImpl) formatWcProfileAssociates(ctx context.Context, profile *dto.ProfileInfo) (associates []*pb.TaskDetailNssWcProfileRsp_Associate) {
	associates = make([]*pb.TaskDetailNssWcProfileRsp_Associate, 0)
	if len(profile.Associates) > 0 {
		for _, item := range profile.Associates {
			var targetPrimaryName = item.TargetPrimaryName
			if len(targetPrimaryName) <= 0 {
				targetPrimaryName = item.TargetEntityId
			}
			associates = append(associates, &pb.TaskDetailNssWcProfileRsp_Associate{
				TargetEntityId:    proto.String(item.TargetEntityId),
				Type:              proto.String(item.Type),
				TargetPrimaryName: proto.String(targetPrimaryName),
			})
		}
	}
	return
}

func (e insDueDiligenceImpl) formatWcProfileSources(ctx context.Context, profile *dto.ProfileInfo) (sources []*pb.TaskDetailNssWcProfileRsp_Sources) {
	sources = make([]*pb.TaskDetailNssWcProfileRsp_Sources, 0)
	if len(profile.Weblinks) > 0 {
		for _, item := range profile.Weblinks {
			sources = append(sources, &pb.TaskDetailNssWcProfileRsp_Sources{
				Uri: proto.String(item.Uri),
			})
		}
	}
	return
}

func (e insDueDiligenceImpl) TaskDetailNssWcResultsIds(ctx context.Context, request *pb.TaskDetailNssWcResultsIdsReq, response *pb.TaskDetailNssWcResultsIdsRsp) error {
	bus, err := business.NewNssTask(ctx)
	if err != nil {
		return err
	}

	cond := &dto.NssTaskDetailListQuery{
		NssTaskId:     request.GetParams().GetNssTaskId(),
		MatchStatus:   request.GetParams().GetMatchStatus(),
		MatchType:     request.GetParams().GetMatchType(),
		MatchStrength: request.GetParams().GetMatchStrength(),
		ProfileStatus: request.GetParams().GetProfileStatus(),

		OrderBy: slice.ImplodeWithComma([]string{
			`case is_matched when "HIT" then 2 else 1 end desc`,
			`case match_status when "HIT" then 3 when "SUSPECTED" then 2 else 1 end desc`,
			`case match_strength when "EXACT" then 5 when "STRONG" then 4 when "MEDIUM" then 3 when "WEAK" then 2 else 1  end desc`,
			`profile_id asc`,
		}),
	}
	var list []*db_model.NssTaskDetail
	if list, _, err = bus.NssWcResults(ctx, cond); err != nil {
		return err
	}

	ids := make([]int64, 0, len(list))
	for _, v := range list {
		ids = append(ids, int64(v.Id))
	}
	response.SetIds(ids)
	return nil
}
