package db_func

import "github.com/GoMateoGo/gen_db_excel/initialize/core/gormx"

// 数据表信息
type TableInfo struct {
	//ColumNname        string // 字段名称
	//ColumnType    string // 字段类型
	//ColumnComment string // 字段备注
	FieldName    string // 字段名称
	FieldType    string // 字段类型
	FieldComment string // 字段备注
}

// 获取指定数据库下所有的表信息
func GetTableInfo(dbInfo gormx.DbInfo) []string {
	var tableName []string
	dbInfo.Handle.Raw("SELECT table_name FROM information_schema.tables WHERE table_schema = ?", dbInfo.DbName).Scan(&tableName)
	return tableName
}

// 获取指定表下的字段信息
func GetTableColumnInfo(dbInfo gormx.DbInfo, tableName string) []TableInfo {
	var tableInfo []TableInfo
	dbInfo.Handle.Raw(
		`SELECT COLUMN_NAME as field_name, COLUMN_TYPE as field_type, COLUMN_COMMENT as field_comment
	FROM information_schema.columns WHERE table_schema = ? AND table_name = ?
	ORDER BY ordinal_position`,
		dbInfo.DbName, tableName).Scan(&tableInfo)
	return tableInfo
}
