
func (t *TaskDetail) GetTaskIdListByQuery(ctx context.Context, query *dto.TaskDetailQuery) ([]uint32, error) {
	return t.repos.GetTaskIdList(ctx, query)
}