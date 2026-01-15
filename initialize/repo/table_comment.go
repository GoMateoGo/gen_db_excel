package repo

import (
	"github.com/GoMateoGo/gen_db_excel/initialize/core/gormx"
	"github.com/GoMateoGo/gen_db_excel/initialize/model"
)

// 获取当前库下的所有表描述
func GetAllTableCommentMap(dbInfo gormx.DbInfo) (map[string]string, error) {
	var list []model.TableComment
	if err := dbInfo.Handle.Model(&model.TableComment{}).
		Find(&list).Error; err != nil {
		return nil, err
	}

	retMap := make(map[string]string)
	for _, v := range list {
		retMap[v.Table] = v.Comment
	}

	return retMap, nil
}
