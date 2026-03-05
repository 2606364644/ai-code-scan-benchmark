package utils

import (
	"fmt"

	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/enum"
	"gitlab.futunn.com/institution/ins_due_diligence_svr/internal/app/model/dto"
)

func GetPaginator(pageNum, pageSize, total int64) *dto.Page {
	paginator := &dto.Page{
		PageNum:    pageNum,
		PageSize:   pageSize,
		PageCount:  0,
		TotalPage:  1,
		TotalCount: total,
	}
	if total > 0 && pageSize != 0 {
		paginator.TotalPage = (total-1)/pageSize + 1
	}
	var pageCount int64
	if paginator.TotalPage < pageNum {
		pageCount = 0
	} else if paginator.TotalPage == pageNum {
		pageCount = total - ((pageNum - 1) * pageSize)
	} else {
		pageCount = pageSize
	}
	paginator.PageCount = pageCount
	return paginator
}

func ParseSelectCondition(ori *gorm.DB, selectScope *dto.SelectScope, idField string) (ret *gorm.DB) {
	ret = ori
	if selectScope.SelectType == "" {
		return
	}
	if selectScope.SelectType == enum.SelectTypeAll {
		if len(selectScope.UnselectIds) > 0 {
			ret = ret.Where(fmt.Sprintf("%s NOT IN (?)", idField), selectScope.UnselectIds)
		}
	} else {
		if len(selectScope.Ids) > 0 {
			ret = ret.Where(fmt.Sprintf("%s IN (?)", idField), selectScope.Ids)
		}
	}
	return
}
