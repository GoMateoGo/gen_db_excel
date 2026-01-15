package excel

import (
	"fmt"
	"strings"

	"github.com/GoMateoGo/gen_db_excel/initialize/core/gormx"
	"github.com/GoMateoGo/gen_db_excel/initialize/repo"
	"github.com/GoMateoGo/gen_db_excel/lib/db_func"
	"github.com/xuri/excelize/v2"
)

// sheetStyles holds the style IDs for different cell types in a worksheet.
type sheetStyles struct {
	header int
	center int
	left   int
}

// 创建excel
func CreateExcelFile(dbInfo gormx.DbInfo, tableCommentMap map[string]string) error {
	f := excelize.NewFile()
	defer f.Close()

	// 1. 注册所有需要的样式
	styles, err := registerStyles(f)
	if err != nil {
		return err
	}

	// 2. 获取数据库下所有的表信息
	tableList := db_func.GetTableInfo(dbInfo)

	// 3. 遍历所有表, 为每个表创建一个工作表
	for _, tableName := range tableList {
		tableComment, ok := tableCommentMap[tableName]
		if !ok {
			fmt.Printf("没有找到表[%s]的描述, 跳过...\n", tableName)
			continue
		}

		fmt.Printf("正在生成表[%s]的Excel文件...", tableName)
		columnList := db_func.GetTableColumnInfo(dbInfo, tableName)
		if err := generateSheetForTable(f, dbInfo, tableName, tableComment, columnList, styles); err != nil {
			// 如果为单个表生成工作表失败, 记录错误并继续处理下一个表
			fmt.Printf("为表[%s]生成工作表时出错: %v\n", tableName, err)
			continue
		}
	}

	// 4. 删除默认的Sheet1
	f.DeleteSheet("Sheet1")

	// 5. 根据指定路径保存文件
	if err := f.SaveAs(fmt.Sprintf("%s_schema.xlsx", dbInfo.DbName)); err != nil {
		return fmt.Errorf("保存Excel文件失败: %v", err)
	}

	return nil
}

// registerStyles 创建并注册工作簿所需的所有单元格样式
func registerStyles(f *excelize.File) (*sheetStyles, error) {
	// 统一边框样式：虚线
	border := []excelize.Border{
		{Type: "left", Color: "000000", Style: 2},
		{Type: "top", Color: "000000", Style: 2},
		{Type: "bottom", Color: "000000", Style: 2},
		{Type: "right", Color: "000000", Style: 2},
	}

	// 标题样式: 绿色背景, 居中, 虚线边框
	headerStyle, err := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#90EE90"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    border,
	})
	if err != nil {
		return nil, fmt.Errorf("创建标题样式失败: %v", err)
	}

	// 内容居中样式
	centerStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    border,
	})
	if err != nil {
		return nil, fmt.Errorf("创建居中样式失败: %v", err)
	}

	// 内容左对齐样式
	leftStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    border,
	})
	if err != nil {
		return nil, fmt.Errorf("创建左对齐样式失败: %v", err)
	}

	return &sheetStyles{
		header: headerStyle,
		center: centerStyle,
		left:   leftStyle,
	}, nil
}

// generateSheetForTable 为单个数据库表创建并填充一个工作表
func generateSheetForTable(f *excelize.File, dbInfo gormx.DbInfo, tableName, tableComment string, columnList []db_func.TableInfo, styles *sheetStyles) error {
	sheetName := sanitizeSheetName(tableName)
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("创建excel工作表[%s]时错误: %v", sheetName, err)
	}

	// 设置表头
	if err := setSheetHeader(f, sheetName, dbInfo.DbName, tableComment, styles.header); err != nil {
		return err
	}

	// 写入数据
	writeSheetData(f, sheetName, columnList, styles)

	// 调整格式
	if err := formatSheet(f, sheetName, len(columnList)); err != nil {
		return err
	}

	return nil
}

// setSheetHeader 设置工作表的表头内容和样式
func setSheetHeader(f *excelize.File, sheetName, dbName, tableComment string, styleID int) error {
	f.SetCellValue(sheetName, "A1", dbName)
	if err := f.MergeCell(sheetName, "A1", "B1"); err != nil {
		return fmt.Errorf("合并单元格 A1:B1 失败: %v", err)
	}
	f.SetCellValue(sheetName, "C1", tableComment)
	f.SetCellValue(sheetName, "A2", "字段名")
	f.SetCellValue(sheetName, "B2", "字段类型")
	f.SetCellValue(sheetName, "C2", "备注")
	if err := f.SetCellStyle(sheetName, "A1", "C2", styleID); err != nil {
		return fmt.Errorf("设置表头样式失败: %v", err)
	}
	return nil
}

// writeSheetData 将表的列信息写入工作表
func writeSheetData(f *excelize.File, sheetName string, columnList []db_func.TableInfo, styles *sheetStyles) {
	for i, column := range columnList {
		row := i + 3
		addrA := fmt.Sprintf("A%d", row)
		addrB := fmt.Sprintf("B%d", row)
		addrC := fmt.Sprintf("C%d", row)

		f.SetCellValue(sheetName, addrA, column.FieldName)
		f.SetCellValue(sheetName, addrB, column.FieldType)
		f.SetCellValue(sheetName, addrC, column.FieldComment)

		// 为单元格设置样式
		f.SetCellStyle(sheetName, addrA, addrA, styles.center)
		f.SetCellStyle(sheetName, addrB, addrB, styles.center)
		f.SetCellStyle(sheetName, addrC, addrC, styles.left)
	}
}

// formatSheet 调整工作表的列宽和行高
func formatSheet(f *excelize.File, sheetName string, columnCount int) error {
	// --- 自动调整列宽 ---
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return fmt.Errorf("获取 '%s' 工作表的行数据失败: %v", sheetName, err)
	}

	maxLenA, maxLenB, maxLenC := 0, 0, 0
	for _, row := range rows {
		if len(row) > 0 && len(row[0]) > maxLenA {
			maxLenA = len(row[0])
		}
		if len(row) > 1 && len(row[1]) > maxLenB {
			maxLenB = len(row[1])
		}
		if len(row) > 2 && len(row[2]) > maxLenC {
			maxLenC = len(row[2])
		}
	}

	f.SetColWidth(sheetName, "A", "A", float64(maxLenA)*1.4+5)
	f.SetColWidth(sheetName, "B", "B", float64(maxLenB)*1.4+5)
	f.SetColWidth(sheetName, "C", "C", float64(maxLenC)*1.2+5)

	// --- 设置统一行高 ---
	for i := 1; i <= columnCount+2; i++ {
		if err := f.SetRowHeight(sheetName, i, 35); err != nil {
			return fmt.Errorf("为第 %d 行设置行高失败: %v", i, err)
		}
	}
	return nil
}

// 生成所有数据库的Excel文件
func GenerateAllExcel() error {

	dbInfoList := gormx.GetLikeDbInfo() // 获取所有已连接的数据库信息
	for _, v := range dbInfoList {

		fmt.Printf("开始处理数据库: %s\n", v.DbName)
		// 获取所有表描述
		tableCommentMap, err := repo.GetAllTableCommentMap(v)
		if err != nil {
			fmt.Printf("获取数据库[%s]的所有表描述失败: %v\n", v.DbName, err)
			return err
		}

		// 生成Excel文件
		err = CreateExcelFile(v, tableCommentMap)
		if err != nil {
			fmt.Printf("生成Excel文件失败: %v\n", err)
			return err
		}
	}

	return nil
}

// sanitizeSheetName removes invalid characters for Excel sheet names.
func sanitizeSheetName(name string) string {
	r := strings.NewReplacer(
		`*`, "", `?`, "", `:`, "", `\`, "", `/`, "", `[`, "", `]`, "",
	)
	name = r.Replace(name)
	if len(name) > 31 {
		name = name[:31]
	}
	return name
}
