package dao

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	fsvcbase "gitlab.futunn.com/efficiency/fsvc_common/base"

	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/dao/mysql"

	"gitlab.futunn.com/efficiency/dev_workflow/internal/app/model"
)

type DevTaskDao struct {
}

func (d *DevTaskDao) ListAppByWorkItem(ctx context.Context, workItemId int64, workItemProjectKey string, workItemTypeKey string) ([]string, error) {
	var result []string
	devTasks, listErr := d.ListByFilters(ctx, map[string]string{
		"work_item_id":          strconv.FormatInt(workItemId, 10),
		"work_item_project_key": workItemProjectKey,
		"work_item_type_key":    workItemTypeKey,
	})
	if listErr != nil {
		return nil, listErr
	} else if len(devTasks) == 0 {
		return nil, nil
	} else {
		for _, devTask := range devTasks {
			result = append(result, devTask.AppName)
		}
	}
	return result, nil
}

func (d *DevTaskDao) ListByFilters(ctx context.Context, filters map[string]string) (devTasks []*model.TDevTask, err error) {
	db, err := mysql.GetOrm(ctx)
	if err != nil {
		return
	}
	query := db.Model(model.TDevTask{})
	for key, value := range filters {
		// 列名以_开头则认为是not in匹配
		column := strings.TrimPrefix(key, "_")
		operator := "IN"
		if column != key {
			operator = "NOT IN"
		}
		if column == "swimlane" {
			swimlanes, swimlaneErr := NewTaskSwimlaneDao().ListByFilters(ctx, map[string]string{key: value})
			if swimlaneErr != nil {
				return nil, swimlaneErr
			}
			var devTaskIds []int64
			for _, swimlane := range swimlanes {
				devTaskIds = append(devTaskIds, swimlane.TaskID)
			}
			query = query.Where("id IN (?)", devTaskIds)
		} else if column == "swimlane_domain" {
			domains, domainErr := NewTaskSwimlaneDomainDao().ListByFilters(ctx, map[string]string{key: value})
			if domainErr != nil {
				return nil, domainErr
			}
			var devTaskIds []int64
			for _, domain := range domains {
				devTaskIds = append(devTaskIds, domain.TaskID)
			}
			query = query.Where("id IN (?)", devTaskIds)
		} else if column == "swimlane_deploy_group_id" {
			dgs, dgErr := NewTaskSwimlaneDeployGroupDao().ListByFilters(ctx, map[string]string{key: value})
			if dgErr != nil {
				return nil, dgErr
			}
			var devTaskIds []int64
			for _, dg := range dgs {
				devTaskIds = append(devTaskIds, dg.TaskID)
			}
			query = query.Where("id IN (?)", devTaskIds)
		} else {
			// 获取列类型，如果列名不在白名单中，GetColumnType 返回空，跳过此条件
			columnType := d.GetColumnType(column)
			if columnType == "" {
				continue
			}
			if columnType == "int64" {
				values := make([]int64, 0)
				for _, v := range strings.Split(value, ",") {
					num, numErr := strconv.ParseInt(v, 10, 64)
					if numErr != nil {
						return nil, fsvcbase.BadRequestError.New("指定的%s参数有误, 无法转换成int: %s", column, numErr.Error())
					}
					values = append(values, num)
				}
				query = query.Where(fmt.Sprintf("%s %s (?)", column, operator), values)
			} else if columnType == "string" {
				values := strings.Split(value, ",")
				query = query.Where(fmt.Sprintf("%s %s (?)", column, operator), values)
			}
		}
	}
	if err = query.Find(&devTasks).Error; err != nil {
		err = fsvcbase.InternalDBErr.New("查询TDevTask列表时报错: %s", err.Error())
		return
	}
	return
}
