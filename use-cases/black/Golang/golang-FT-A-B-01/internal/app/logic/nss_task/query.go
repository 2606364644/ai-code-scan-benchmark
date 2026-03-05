package nss_task

import (
	"context"
	"fmt"
	"time"

	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/env"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/str"

	"github.com/jinzhu/copier"
	"gitlab.futunn.com/esop-golang/common_helper/common/orm"
	"gitlab.futunn.com/esop-golang/translator/pkg/i18n"
	"gitlab.futunn.com/esop-golang/util_basic/xslice"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/enum"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/errors"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/helper/log"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/mysql"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/infra/repos"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/db/ins_due_diligence"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/dto"
)

type QueryLogic interface {

	GetNssTasksByWcStatus(ctx context.Context, taskId uint32, wcStatus []string) (tasks []dto.NssTask, err error)

	GetById(ctx context.Context, id int64) (*dto.NssTask, error)

	GetListByTaskId(ctx context.Context, taskId uint32) (list []dto.NssTask, err error)

	GetEntityInfo(ctx context.Context, id int64) (entityInfo *dto.NssTaskEntityInfo, err error)

	GetLastNssTask(ctx context.Context, currentId int64, cnCaseSystemId string, usCaseSystemId string) (nssTask *dto.NssTask, exits bool, err error)

	BatchGetLastNssTask(ctx context.Context, systemIDList []string, columns []string) (map[string]*dto.NssTask, error)

	GetNssTaskDetailByProfileId(ctx context.Context, nssTaskId int64, profileId string) (nssTaskDetail *ins_due_diligence.NssTaskDetail, err error)

	GetNssTaskDetailById(ctx context.Context, nssTaskId int64, nssTaskDetailId int64) (nssTaskDetail *ins_due_diligence.NssTaskDetail, err error)

	GetDetailsByCond(ctx context.Context, cond *dto.NssTaskDetailListQuery) (details []*ins_due_diligence.NssTaskDetail, err error)

	TotalDetailsByCond(ctx context.Context, cond *dto.NssTaskDetailListQuery) (count int64, err error)

	GetMatchResultMapByTaskIds(ctx context.Context, taskIds []uint32) (res map[uint32][]string, err error)

	GetTaskMatchTypeMap(ctx context.Context, taskIds []uint32) (matchTypeUnionMap map[uint32]int32, err error)

	GetNssTaskDetailByNssTaskID(ctx context.Context, nssTaskId int64) (nssTaskDetail []*ins_due_diligence.NssTaskDetail, err error)

	BatchGetNssTaskDetailByNssTaskIDList(ctx context.Context, nssTaskIDList []uint32, columns []string) (detailList []*ins_due_diligence.NssTaskDetail, err error)

	BatchGetNssTaskMatchTypeUnion(ctx context.Context, nssTaskIds []uint32) (map[uint32]int32, error)

	BatchGetTaskMatchTypeUnion(ctx context.Context, taskIds []uint32) (map[uint32]int32, error)
}

type Query struct {
	taskRepo          mysql.TaskRepo
	nssTaskRepo       mysql.NssTaskRepo
	taskRelationRepo  mysql.TaskRelationEntityRepo
	nssTaskDetailRepo *repos.NssTaskDetailRepos
	taskRepos         *repos.TaskRepos
	nssTaskRepos      *repos.NssTaskRepos
	wcCaseRepo        mysql.WcCaseRepo
}

func NewQuery(db *gorm.DB) *Query {
	return &Query{
		taskRepo:          mysql.NewTask(),
		nssTaskRepo:       mysql.NewNssTask(),
		taskRelationRepo:  mysql.NewTaskRelationEntity(),
		nssTaskDetailRepo: repos.NewNssTaskDetailRepos(db),
		taskRepos:         repos.NewTaskRepos(db),
		nssTaskRepos:      repos.NewNssTaskRepos(db),
		wcCaseRepo:        mysql.NewWcCase(),
	}
}

func (q *Query) GetNssTasksByWcStatus(ctx context.Context, taskId uint32, wcStatus []string) (tasks []dto.NssTask, err error) {
	cond := orm.NewQueryCond().AddEqual("task_id", taskId).AddIn("wc_status", wcStatus)
	if err = q.nssTaskRepo.All(ctx, cond, &tasks); err != nil {
		log.ErrorWithReport(ctx, "根据wc状态查询NSS任务异常", log.ErrorField(err))
		return
	}
	log.Info(ctx, "根据wc状态查询NSS任务 结束", log.Any("count", len(tasks)))
	return
}

func (q *Query) GetById(ctx context.Context, id int64) (*dto.NssTask, error) {
	res := &dto.NssTask{}
	if err := q.nssTaskRepo.GetById(ctx, id, res); err != nil {
		log.ErrorWithReport(ctx, "根据任务id查询NSS任务数据异常", log.Any("id", id), log.ErrorField(err))
		return nil, err
	}
	return res, nil
}

func (q *Query) GetListByTaskId(ctx context.Context, taskId uint32) (list []dto.NssTask, err error) {
	if err = q.nssTaskRepo.All(ctx, &dto.NssTaskCond{TaskId: taskId, Order: orm.OrderBy{"entity_type asc"}}, &list); err != nil {
		log.ErrorWithReport(ctx, "根据任务id查询NSS任务数据异常", log.Any("taskId", taskId), log.ErrorField(err))
		return
	}
	log.Info(ctx, "根据任务id查询NSS任务数据 结束", log.Any("count", len(list)))
	return
}

func (q *Query) GetEntityInfo(ctx context.Context, id int64) (entityInfo *dto.NssTaskEntityInfo, err error) {

	nssTask := &dto.NssTask{}
	if err = q.nssTaskRepo.GetById(ctx, id, nssTask); err != nil {
		if orm.IsDBNotFundErr(err) {
			err = errors.TaskNotExistErr.Wrap()
			log.Info(ctx, "NSS任务不存在", log.Any("id", id))
			return
		}
		log.ErrorWithReport(ctx, "获取NSS任务信息失败", log.ErrorField(err))
		return
	}
	entityInfo = &dto.NssTaskEntityInfo{
		Id:               int64(nssTask.Id),
		NameUs:           nssTask.NameUs,
		NameCn:           nssTask.NameCn,
		Cid:              int64(nssTask.Cid),
		CnCaseSystemId:   nssTask.CnCaseSystemId,
		UsCaseSystemId:   nssTask.UsCaseSystemId,
		EntityType:       int8(nssTask.EntityType),
		IncorporationNum: nssTask.IncorporationNum,
	}

	if nssTask.EntityType == enum.EntityTypeCompany {
		task := &dto.Task{}
		if err = q.taskRepo.GetById(ctx, int64(nssTask.TaskId), task); err != nil {
			log.ErrorWithReport(ctx, "获取尽调任务信息失败", log.ErrorField(err))
			return
		}
		entityInfo.EntityTypeText = i18n.TransByZhCN(ctx, enum.GetOwnerType(ctx, enum.OwnerTypeLegalPerson))
		entityInfo.Region = task.RegisteredCountry
		entityInfo.RegionText = str.GetNationWithLang(ctx, task.RegisteredCountry)
	} else {
		relation := &dto.TaskRelationEntity{}
		if err = q.taskRelationRepo.GetById(ctx, int64(nssTask.EntityId), relation); err != nil {
			log.ErrorWithReport(ctx, "获取关联人信息失败", log.ErrorField(err))
			return
		}
		entityInfo.EntityTypeText = i18n.TransByZhCN(ctx, enum.GetOwnerType(ctx, relation.OwnerType))
		entityInfo.Region = relation.Nation
		entityInfo.RegionText = str.GetNationWithLang(ctx, relation.Nation)
		entityInfo.Gender = relation.Gender
		entityInfo.GenderText = i18n.TransByZhCN(ctx, enum.GetGenderType(ctx, relation.Gender))
		entityInfo.Birthday = relation.Birthday
		entityInfo.ResidenceCountry = relation.ResidenceCountry
		entityInfo.ResidenceCountryText = str.GetNationWithLang(ctx, relation.ResidenceCountry)
	}

	if env.IsSg() {
		if err = q.replaceCaseSystemIdWithCaseId(ctx, entityInfo); err != nil {
			log.ErrorWithReport(ctx, "替换case_system_id为case_id失败", log.ErrorField(err))
			return
		}
	}
	log.Info(ctx, "获取nss任务实体信息 结束", log.Any("entityInfo", entityInfo))
	return
}

func (q *Query) GetLastNssTask(ctx context.Context, currentId int64, cnCaseSystemId string, usCaseSystemId string) (*dto.NssTask, bool, error) {
	var (
		join      = ins_due_diligence.Task{}
		tmpSql    = fmt.Sprintf("select id from %v where status !=%v and delete_time = 0", join.TableName(), enum.TaskStatusStop)
		cnNssTask = &dto.NssTask{}
		usNssTask = &dto.NssTask{}
		err       error
	)

	if len(cnCaseSystemId) > 0 {
		cond := orm.NewQueryCond().AddNotEqual("id", currentId).
			AddWheres(fmt.Sprintf("task_id in (%v)", tmpSql)).
			AddEqual("cn_case_system_id", cnCaseSystemId).
			AddOrderBy(enum.OrderByIdDesc)
		if err = q.nssTaskRepo.First(ctx, cond, cnNssTask); err != nil {
			if !orm.IsDBNotFundErr(err) {
				log.ErrorWithReport(ctx, "获取NSS任务信息失败", log.ErrorField(err))
				return nil, false, err
			}
		}
	}

	if len(usCaseSystemId) > 0 {
		cond := orm.NewQueryCond().AddNotEqual("id", currentId).
			AddWheres(fmt.Sprintf("task_id in (%v)", tmpSql)).
			AddEqual("us_case_system_id", usCaseSystemId).
			AddOrderBy(enum.OrderByIdDesc)
		if err = q.nssTaskRepo.First(ctx, cond, usNssTask); err != nil {
			if !orm.IsDBNotFundErr(err) {
				log.ErrorWithReport(ctx, "获取NSS任务信息失败", log.ErrorField(err))
				return nil, false, err
			}
		}
	}

	if (cnNssTask != nil && cnNssTask.Id > 0) && (usNssTask == nil || usNssTask.Id <= 0) {
		return cnNssTask, true, nil
	}

	if (cnNssTask == nil || cnNssTask.Id <= 0) && (usNssTask != nil && usNssTask.Id > 0) {
		return usNssTask, true, nil
	}

	if (cnNssTask != nil && cnNssTask.Id > 0) && (usNssTask != nil && usNssTask.Id > 0) {
		if cnNssTask.Id > usNssTask.Id {
			return cnNssTask, true, nil
		} else {
			return usNssTask, true, nil
		}
	}
	return &dto.NssTask{}, false, nil
}

func (q *Query) BatchGetLastNssTaskOld(ctx context.Context, systemIDList []string) (map[string]*dto.NssTask, error) {

	var taskIdList []uint32
	if err := q.taskRepos.GetDB().Table("task").Select("id").Where("status != ? and delete_time = 0", enum.TaskStatusStop).Scan(&taskIdList).Error; err != nil {
		log.Error(ctx, "获取所有非中止的任务ID失败", log.ErrorField(err))
		return nil, err
	}
	if len(taskIdList) == 0 {
		log.Info(ctx, "没有非中止的任务ID")
		return nil, nil
	}
	m := make(map[string]*dto.NssTask, len(systemIDList))
	for _, systemID := range systemIDList {
		var nssTask dto.NssTask
		if err := q.nssTaskRepos.GetDB().Table("nss_task").Where("cn_case_system_id = ? or us_case_system_id = ?", systemID, systemID).
			Where("task_id in (?)", taskIdList).
			Order("id desc").First(&nssTask).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				log.Info(ctx, "BatchGetLastNssTask, no last nss task found", log.Any("systemID", systemID))
				continue
			}
			log.Error(ctx, "获取NSS任务信息失败", log.ErrorField(err), log.Any("systemID", systemID))
			return nil, err
		}
		m[systemID] = &nssTask
	}
	return m, nil
}

func (q *Query) BatchGetLastNssTask(ctx context.Context, systemIDList []string, columns []string) (map[string]*dto.NssTask, error) {

	var taskIdList []uint32
	if err := q.taskRepos.GetDB().Table("task").Select("id").Where("status != ? and delete_time = 0", enum.TaskStatusStop).Scan(&taskIdList).Error; err != nil {
		log.Error(ctx, "获取所有非中止的任务ID失败", log.ErrorField(err))
		return nil, err
	}
	if len(taskIdList) == 0 {
		log.Info(ctx, "没有非中止的任务ID")
		return nil, nil
	}

	allNssTasks := make([]*dto.NssTask, 0, len(systemIDList))
	for _, chunkIds := range xslice.Chunk(systemIDList, 200) {
		var nssTasks []*dto.NssTask
		err := q.nssTaskRepos.GetDB().Table("nss_task").Select(columns).
			Where("cn_case_system_id IN ? or us_case_system_id IN ?", chunkIds, chunkIds).
			Order("id DESC").Find(&nssTasks).Error
		if err != nil {
			log.Error(ctx, "获取NssTask任务信息失败", log.ErrorField(err), log.Any("chunkIds", chunkIds))
			return nil, err
		}
		allNssTasks = append(allNssTasks, nssTasks...)
	}
	if len(allNssTasks) == 0 {
		log.Info(ctx, "没有找到对应的NssTask任务")
		return nil, nil
	}
	taskIdMap := make(map[uint32]struct{}, len(taskIdList))
	for _, id := range taskIdList {
		taskIdMap[id] = struct{}{}
	}
	caseSystemIdMap := make(map[string]struct{}, len(systemIDList))
	for _, id := range systemIDList {
		caseSystemIdMap[id] = struct{}{}
	}
	resultMap := make(map[string]*dto.NssTask, len(caseSystemIdMap))
	for _, task := range allNssTasks {

		if _, ok := taskIdMap[task.TaskId]; !ok {
			continue
		}

		_, cnOk := caseSystemIdMap[task.CnCaseSystemId]
		_, usOk := caseSystemIdMap[task.UsCaseSystemId]

		_, retCnOk := resultMap[task.CnCaseSystemId]
		_, retUsOk := resultMap[task.UsCaseSystemId]

		if cnOk && !retCnOk {
			resultMap[task.CnCaseSystemId] = task
		}

		if usOk && !retUsOk {
			resultMap[task.UsCaseSystemId] = task
		}
	}
	return resultMap, nil
}

func (q *Query) GetNssTaskDetailByProfileId(ctx context.Context, nssTaskId int64, profileId string) (nssTaskDetail *ins_due_diligence.NssTaskDetail, err error) {
	if nssTaskDetail, err = q.nssTaskDetailRepo.First(q.nssTaskDetailRepo.TableName(nssTaskId), map[string]interface{}{"nss_task_id": nssTaskId, "profile_id": profileId}); err != nil {
		log.ErrorWithReport(ctx, "获取NSS任务信息失败", log.ErrorField(err))
		return nil, err
	}
	return nssTaskDetail, nil
}

func (q *Query) GetNssTaskDetailById(ctx context.Context, nssTaskId int64, nssTaskDetailId int64) (nssTaskDetail *ins_due_diligence.NssTaskDetail, err error) {
	if nssTaskDetail, err = q.nssTaskDetailRepo.First(q.nssTaskDetailRepo.TableName(nssTaskId), map[string]interface{}{"id": nssTaskDetailId}); err != nil {
		log.ErrorWithReport(ctx, "id查询wc结果失败", log.ErrorField(err))
		return nil, err
	}
	return nssTaskDetail, nil
}

func (q *Query) GetDetailsByCond(ctx context.Context, cond *dto.NssTaskDetailListQuery) (details []*ins_due_diligence.NssTaskDetail, err error) {
	if details, err = q.nssTaskDetailRepo.Query(cond); err != nil {
		log.ErrorWithReport(ctx, "根据条件获取wc结果数据失败", log.Any("cond", cond), log.ErrorField(err))
		return
	}
	log.Info(ctx, "根据条件获取wc结果数据 结束")
	return
}

func (q *Query) TotalDetailsByCond(ctx context.Context, cond *dto.NssTaskDetailListQuery) (count int64, err error) {
	newCond := &dto.NssTaskDetailListQuery{}
	if err = copier.Copy(newCond, cond); err != nil {
		return
	}
	newCond.PageNum = 0
	newCond.PageSize = 0
	if count, err = q.nssTaskDetailRepo.Count(newCond); err != nil {
		log.ErrorWithReport(ctx, "根据条件获取wc结果数据总数失败", log.Any("newCond", newCond), log.ErrorField(err))
		return
	}
	log.Info(ctx, "根据条件获取wc结果数据总数 结束", log.Any("count", count))
	return
}

func (q *Query) GetMatchResultMapByTaskIds(ctx context.Context, taskIds []uint32) (res map[uint32][]string, err error) {
	cond := orm.NewQueryCond().
		AddIn("task_id", taskIds).
		AddEqual("match_status", enum.NssMatchStatusOther).
		AddColumns("task_id", "match_result").
		AddOrderBy(enum.OrderByIdDesc)
	list := make([]dto.NssTask, 0)
	if err = q.nssTaskRepo.All(ctx, cond, &list); err != nil {
		log.ErrorWithReport(ctx, "根据尽调任务IDS获取匹配类型为OTHER的命中结论失败", log.Any("taskIds", taskIds), log.ErrorField(err))
		return
	}
	res = make(map[uint32][]string)
	for _, item := range list {
		if _, ok := res[item.TaskId]; !ok {
			res[item.TaskId] = make([]string, 0)
		}
		res[item.TaskId] = append(res[item.TaskId], item.MatchResult)
	}
	log.Info(ctx, "根据尽调任务IDS获取匹配类型为OTHER的命中结论 结束")
	return
}

func (q *Query) GetTaskMatchTypeMap(ctx context.Context, taskIds []uint32) (matchTypeUnionMap map[uint32]int32, err error) {

	var nssTaskList []dto.LatestNssTaskItem
	cond := orm.NewQueryCond().AddIn("task_id", taskIds)
	if err = q.nssTaskRepo.AllFix(ctx, cond, &nssTaskList); err != nil {
		log.ErrorWithReport(ctx, "[Query]GetLastTaskMap-查询数据库异常", log.Any("cond", cond), log.ErrorField(err))
		return
	}
	ids := make([]uint32, 0, len(nssTaskList))
	nssTaskMap := make(map[uint32]dto.LatestNssTaskItem, len(nssTaskList))
	for _, v := range nssTaskList {
		ids = append(ids, v.Id)
		nssTaskMap[v.Id] = v
	}
	log.Info(ctx, "nss任务列表长度", log.Any("nssTaskListLen", len(nssTaskList)))

	start := time.Now().UnixMilli()
	nssTaskDetailList, err := q.BatchGetNssTaskDetailByNssTaskIDList(ctx, ids, []string{"id", "nss_task_id", "match_type", "match_status", "is_matched"})
	if err != nil {
		log.ErrorWithReport(ctx, "[Query]GetTaskMatchTypeMap-批量获取NSS任务详情失败", log.Any("ids", ids), log.ErrorField(err))
		return nil, err
	}
	matchTypeUnionMap = make(map[uint32]int32, len(nssTaskList))
	for _, v := range nssTaskDetailList {
		nssTask, ok := nssTaskMap[v.NssTaskId]
		if !ok {
			log.WarnWithReport(ctx, "[Query]GetTaskMatchTypeMap-nss任务数据异常", log.Any("nssTaskId", v.NssTaskId), log.ErrorField(err))
			continue
		}
		if v.IsMatched != enum.MatchResultHit {
			continue
		}
		matchType := v.MatchType
		if _, ok = matchTypeUnionMap[nssTask.TaskId]; ok {
			matchType |= matchTypeUnionMap[nssTask.TaskId]
		}
		matchTypeUnionMap[nssTask.TaskId] = matchType
	}
	log.Info(ctx, "[GetTaskMatchTypeMap]查询nss_task_detail耗时", log.Any("id_len", len(ids)), log.Any("detail_len", len(nssTaskDetailList)), log.Any("time_cost", time.Now().UnixMilli()-start))
	log.Info(ctx, "[Query]GetTaskMatchTypeMap 结束", log.Any("cond", cond), log.Any("matchTypeUnionMap", matchTypeUnionMap))
	return
}

func (q *Query) GetNssTaskDetailByNssTaskID(ctx context.Context, nssTaskId int64) (nssTaskDetailList []*ins_due_diligence.NssTaskDetail, err error) {
	if nssTaskDetailList, err = q.nssTaskDetailRepo.Find(
		q.nssTaskDetailRepo.TableName(nssTaskId), map[string]interface{}{"nss_task_id": nssTaskId}, []string{"*"}); err != nil {
		log.ErrorWithReport(ctx, "获取NSS任务详情列表失败", log.Any("nssTaskId", nssTaskId), log.ErrorField(err))
		return nil, err
	}
	return nssTaskDetailList, nil
}

func (q *Query) BatchGetNssTaskDetailByNssTaskIDList(ctx context.Context, nssTaskIDList []uint32, columns []string) (detailList []*ins_due_diligence.NssTaskDetail, err error) {

	idMap := make(map[int64][]uint32)
	for _, id := range nssTaskIDList {
		n := int64(id % 100)
		if _, ok := idMap[n]; !ok {
			idMap[n] = make([]uint32, 0)
		}
		idMap[n] = append(idMap[n], id)
	}
	detailList = make([]*ins_due_diligence.NssTaskDetail, 0)

	for tableID, idList := range idMap {
		table := q.nssTaskDetailRepo.TableName(tableID)
		for _, ids := range xslice.Chunk(idList, 50) {
			var result []*ins_due_diligence.NssTaskDetail
			if result, err = q.nssTaskDetailRepo.Find(table, map[string]interface{}{"nss_task_id": ids}, columns); err != nil {
				log.ErrorWithReport(ctx, "批量获取NSS任务详情失败", log.Any("table", table), log.Any("ids", idList), log.ErrorField(err))
				return nil, err
			}
			detailList = append(detailList, result...)
		}
	}
	log.Info(ctx, "BatchGetNssTaskDetailByNssTaskIDList获取NSS任务详情列表", log.Any("nssTaskIDListLen", len(nssTaskIDList)), log.Any("detailListLen", len(detailList)))
	return detailList, nil
}

func (q *Query) BatchGetNssTaskMatchTypeUnion(ctx context.Context, nssTaskIds []uint32) (map[uint32]int32, error) {

	detailList, err := q.BatchGetNssTaskDetailByNssTaskIDList(ctx, nssTaskIds, []string{"nss_task_id", "match_status", "match_type"})
	if err != nil {
		log.ErrorWithReport(ctx, "批量获取NSS任务详情失败", log.Any("nssTaskIds", nssTaskIds), log.ErrorField(err))
		return nil, err
	}

	result := make(map[uint32]int32, len(nssTaskIds))
	for _, detail := range detailList {

		if detail.MatchStatus == enum.MatchResultMiss {
			continue
		}

		if existingMatchType, ok := result[detail.NssTaskId]; ok {
			result[detail.NssTaskId] = existingMatchType | detail.MatchType
		} else {
			result[detail.NssTaskId] = detail.MatchType
		}
	}

	log.Info(ctx, "BatchGetNssTaskMatchTypeUnion", log.Any("nssTaskIdsLen", len(nssTaskIds)), log.Any("resultLen", len(result)))
	return result, nil
}

func (q *Query) BatchGetTaskMatchTypeUnion(ctx context.Context, taskIds []uint32) (map[uint32]int32, error) {
	start := time.Now().UnixMilli()

	var nssTaskList []dto.NssTask
	cond := orm.NewQueryCond().AddIn("task_id", taskIds).AddColumns("id", "task_id")
	if err := q.nssTaskRepo.All(ctx, cond, &nssTaskList); err != nil {
		log.ErrorWithReport(ctx, "根据TaskId查询NssTask列表失败", log.Any("taskIds", taskIds), log.ErrorField(err))
		return nil, err
	}

	if len(nssTaskList) == 0 {
		log.Info(ctx, "BatchGetTaskMatchTypeUnion: 未找到NssTask记录", log.Any("taskIds", taskIds))
		return make(map[uint32]int32), nil
	}

	nssTaskIdToTaskId := make(map[uint32]uint32, len(nssTaskList))
	tableGroupMap := make(map[int64][]uint32)
	for _, nssTask := range nssTaskList {
		nssTaskIdToTaskId[nssTask.Id] = nssTask.TaskId
		tableID := int64(nssTask.Id % 100)
		tableGroupMap[tableID] = append(tableGroupMap[tableID], nssTask.Id)
	}

	log.Info(ctx, "BatchGetTaskMatchTypeUnion: NssTask列表", log.Any("taskIdsLen", len(taskIds)), log.Any("nssTaskListLen", len(nssTaskList)), log.Any("tableCount", len(tableGroupMap)))

	type tableResult struct {
		details []*ins_due_diligence.NssTaskDetail
		err     error
	}

	resultChan := make(chan tableResult, len(tableGroupMap))

	for tableID, nssTaskIds := range tableGroupMap {
		go func(tblID int64, ids []uint32) {
			table := q.nssTaskDetailRepo.TableName(tblID)
			allDetails := make([]*ins_due_diligence.NssTaskDetail, 0)

			for _, chunkIds := range xslice.Chunk(ids, 200) {
				details, err := q.nssTaskDetailRepo.Find(table, map[string]interface{}{"nss_task_id": chunkIds}, []string{"nss_task_id", "match_status", "match_type"})
				if err != nil {
					resultChan <- tableResult{err: err}
					return
				}
				allDetails = append(allDetails, details...)
			}

			resultChan <- tableResult{details: allDetails, err: nil}
		}(tableID, nssTaskIds)
	}

	allDetails := make([]*ins_due_diligence.NssTaskDetail, 0)
	for i := 0; i < len(tableGroupMap); i++ {
		result := <-resultChan
		if result.err != nil {
			log.ErrorWithReport(ctx, "并发查询nss_task_detail失败", log.ErrorField(result.err))
			return nil, result.err
		}
		allDetails = append(allDetails, result.details...)
	}
	close(resultChan)

	log.Info(ctx, "BatchGetTaskMatchTypeUnion: 查询detail完成", log.Any("detailCount", len(allDetails)), log.Any("timeCost", time.Now().UnixMilli()-start))

	result := make(map[uint32]int32, len(taskIds))
	for _, detail := range allDetails {

		if detail.MatchStatus == enum.MatchResultMiss {
			continue
		}

		taskId, ok := nssTaskIdToTaskId[detail.NssTaskId]
		if !ok {
			log.Warn(ctx, "BatchGetTaskMatchTypeUnion: nssTaskId未找到对应的taskId", log.Any("nssTaskId", detail.NssTaskId))
			continue
		}

		if existingMatchType, ok := result[taskId]; ok {
			result[taskId] = existingMatchType | detail.MatchType
		} else {
			result[taskId] = detail.MatchType
		}
	}

	log.Info(ctx, "BatchGetTaskMatchTypeUnion完成", log.Any("taskIdsLen", len(taskIds)), log.Any("resultLen", len(result)), log.Any("totalTimeCost", time.Now().UnixMilli()-start))
	return result, nil
}

func (q *Query) replaceCaseSystemIdWithCaseId(ctx context.Context, entityInfo *dto.NssTaskEntityInfo) error {

	caseSystemIds := make([]string, 0, 2)
	if len(entityInfo.CnCaseSystemId) > 0 {
		caseSystemIds = append(caseSystemIds, entityInfo.CnCaseSystemId)
	}
	if len(entityInfo.UsCaseSystemId) > 0 {
		caseSystemIds = append(caseSystemIds, entityInfo.UsCaseSystemId)
	}

	if len(caseSystemIds) == 0 {
		return nil
	}

	var wcCases []dto.WorldCheckCase
	cond := orm.NewQueryCond().
		AddIn("case_system_id", caseSystemIds).
		AddColumns("case_system_id", "case_id")
	if err := q.wcCaseRepo.All(ctx, cond, &wcCases); err != nil {
		log.ErrorWithReport(ctx, "查询wc_case表失败", log.Any("caseSystemIds", caseSystemIds), log.ErrorField(err))
		return err
	}

	caseSystemIdToCaseId := make(map[string]string, len(wcCases))
	for _, wcCase := range wcCases {
		caseSystemIdToCaseId[wcCase.CaseSystemId] = wcCase.CaseId
	}

	if len(entityInfo.CnCaseSystemId) > 0 {
		if caseId, exists := caseSystemIdToCaseId[entityInfo.CnCaseSystemId]; exists {
			entityInfo.CnCaseSystemId = caseId
		}
	}

	if len(entityInfo.UsCaseSystemId) > 0 {
		if caseId, exists := caseSystemIdToCaseId[entityInfo.UsCaseSystemId]; exists {
			entityInfo.UsCaseSystemId = caseId
		}
	}
	return nil
}
