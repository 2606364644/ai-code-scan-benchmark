package base

import (
	"fmt"

	"gitlab.futunn.com/css_group/soa_std_data_query/internal/app/error_util"
	"gitlab.futunn.com/infra/frpc/pkg/errors"
	"gitlab.futunn.com/infra/frpc/pkg/thirdparty/db/gorm"
)

type SqlArg struct {
	col string
	op  string
}

func (a SqlArg) GetCol() string {
	return a.col
}

func (a SqlArg) GetOp() string {
	return a.op
}

func NewSqlArg(col, op string) SqlArg {
	if op == "" {
		op = "="
	}
	if col == "" {
		if op != "order_by" && op != "limit" && op != "offset" && op != "raw" {
			panic(fmt.Sprintf("invalid SqlArg: %v", SqlArg{col: col, op: op}))
		}
	} else {
		if op != "=" && op != "!=" && op != ">" && op != ">=" && op != "<" && op != "<=" && op != "in" && op != "not in" && op != "like" {
			panic(fmt.Sprintf("invalid SqlArg: %v", SqlArg{col: col, op: op}))
		}
	}
	return SqlArg{col: col, op: op}
}

var OffsetArg = NewSqlArg("", "offset")
var LimitArg = NewSqlArg("", "limit")
var OrderByArg = NewSqlArg("", "order_by")
var RawArg = NewSqlArg("", "raw")

func chainAfter(db *gorm.DB, opts map[SqlArg]interface{}) *gorm.DB {
	if offset, ok := opts[OffsetArg]; ok {
		db = db.Offset(int(offset.(int32)))
		delete(opts, OffsetArg)
	}
	if limit, ok := opts[LimitArg]; ok {
		db = db.Limit(int(limit.(int32)))
		delete(opts, LimitArg)
	}
	if orderBy, ok := opts[OrderByArg]; ok {
		switch newOrderBy := orderBy.(type) {
		case string:
			{
				db = db.Order(newOrderBy)
			}
		case []string:
			{
				for _, v := range newOrderBy {
					db = db.Order(v)
				}
			}
		}
		delete(opts, OrderByArg)
	}
	return db
}

func chainMiddle(db *gorm.DB, opts map[SqlArg]interface{}, filterFields []string) (*gorm.DB, error) {
	for k, value := range opts {
		col := k.col
		operand := k.op
		if operand == "" {
			operand = "="
		}
		exist := false
		for _, v := range filterFields {
			if v == col {
				exist = true
				break
			}
		}
		if !exist && k != RawArg {
			continue
		}
		if k == RawArg {
			switch newRaw := value.(type) {
			case string:
				{
					db = db.Where(newRaw)
				}
			case []string:
				{
					for _, v := range newRaw {
						db = db.Where(v)
					}
				}
			default:
				{
					return nil, errors.WithStack(errors.New(fmt.Sprintf("invalid raw sql, %v", value)))
				}
			}
		} else {
			db = db.Where(fmt.Sprintf("%s %s ?", col, operand), value)
		}
		delete(opts, k)
	}
	return db, nil
}

func chain(db *gorm.DB, opts map[SqlArg]interface{}, filterFields []string, useChainAfter bool, chainBefore func(db *gorm.DB, opts map[SqlArg]interface{}) *gorm.DB) (*gorm.DB, error) {
	optsCopy := make(map[SqlArg]interface{})
	for k, v := range opts {
		if !useChainAfter && (k == OffsetArg || k == LimitArg || k == OrderByArg) {
			continue
		}
		optsCopy[k] = v
	}
	if chainBefore != nil {
		db = chainBefore(db, optsCopy)
	}
	db, err := chainMiddle(db, optsCopy, filterFields)
	if err != nil {
		return nil, err
	}
	if useChainAfter {
		db = chainAfter(db, optsCopy)
	}
	if len(optsCopy) > 0 {
		return nil, errors.WithStack(errors.New(fmt.Sprintf("invalid query options, %v", optsCopy)))
	}
	return db, nil
}

func Chain(db *gorm.DB, opts map[SqlArg]interface{}, filterFields []string, chainBefore func(db *gorm.DB, opts map[SqlArg]interface{}) *gorm.DB) (*gorm.DB, error) {
	if opts == nil {
		opts = make(map[SqlArg]interface{})
	}
	return chain(db, opts, filterFields, true, chainBefore)
}

func ChainWithoutChainAfter(db *gorm.DB, opts map[SqlArg]interface{}, filterFields []string, chainBefore func(db *gorm.DB, opts map[SqlArg]interface{}) *gorm.DB) (*gorm.DB, error) {
	if opts == nil {
		opts = make(map[SqlArg]interface{})
	}
	return chain(db, opts, filterFields, false, chainBefore)
}

func QueryList(db *gorm.DB, recs interface{}, opts map[SqlArg]interface{}, filterFields []string, chainBefore func(db *gorm.DB, opts map[SqlArg]interface{}) *gorm.DB) error {
	db, err := Chain(db, opts, filterFields, chainBefore)
	if err != nil {
		return err
	}
	err = db.Find(recs).Error
	if err != nil {
		return errors.Wrap(error_util.DBOpErrorInfo, err.Error())
	}
	return nil
}

func Count(db *gorm.DB, model interface{}, opts map[SqlArg]interface{}, filterFields []string, chainBefore func(db *gorm.DB, opts map[SqlArg]interface{}) *gorm.DB) (int64, error) {
	db, err := ChainWithoutChainAfter(db, opts, filterFields, chainBefore)
	if err != nil {
		return 0, err
	}
	var count int64
	err = db.Model(model).Count(&count).Error
	if err != nil {
		return count, errors.Wrap(error_util.DBOpErrorInfo, err.Error())
	}
	return count, nil
}
