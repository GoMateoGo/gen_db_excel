package gormx

import (
	"log"

	"github.com/GoMateoGo/gen_db_excel/initialize/model"
	"gorm.io/gorm"
)

func InitModels(db *gorm.DB) {
	if err := db.AutoMigrate(
		&model.TableComment{},
	); err != nil {
		log.Fatalf("数据迁移失败:%s", err.Error())
	}
}
