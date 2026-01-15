package main

import (
	"fmt"

	"github.com/GoMateoGo/gen_db_excel/initialize/config"
	"github.com/GoMateoGo/gen_db_excel/initialize/core/gormx"
	"github.com/GoMateoGo/gen_db_excel/lib/excel"
)

func main() {
	// 加载配置文件
	config.InitConfig("config.yaml")

	// 初始化数据库
	gormx.InitDbLink(config.Ptr.DB)

	// 生成所有数据库的Excel文件
	if err := excel.GenerateAllExcel(); err != nil {
		fmt.Printf("生成所有数据库的Excel文件失败: %v\n", err)
		return
	}

	//// 为每个数据库连接生成Excel文件
	//for dbName, dbInstance := range gormx.DBs {
	//	if err := excel.GenerateExcel(dbName, dbInstance); err != nil {
	//		fmt.Printf("Error generating excel for database %s: %v\n", dbName, err)
	//	}
	//}

	// 程序启动成功, 按 Ctrl+C 退出
	//	fmt.Println("程序启动成功, 按 Ctrl+C 退出")
	//
	//	// --- 等待中断信号以实现优雅地关闭 ---
	//	quit := make(chan os.Signal, 1)
	//	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	//	<-quit // 阻塞
	//
	//	// --- 执行清理工作 ---
	//	fmt.Println("正在关闭清理程序, 请稍后...")
	//	fmt.Println("程序已退出")
}
