package gormx

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 用于存储所有数据库连接
var DBs map[string]DbInfo

type TableEngine interface {
	DatabaseName() string // 数据库名
	TableName() string    // 表名
}

// 数据库句柄信息
type DbInfo struct {
	DbName string   // 数据库名
	Handle *gorm.DB // 数据库句柄
}
type DbLinkInfo struct {
	Host            string `yaml:"host" json:"host"`                           // 主机
	Port            int    `yaml:"port" json:"port"`                           // 端口
	DbName          string `yaml:"db_name" json:"db_name"`                     // 数据库名
	User            string `yaml:"user" json:"user"`                           // 用户名
	Password        string `yaml:"password" json:"password"`                   // 密码
	MaxIdleConns    int    `yaml:"max_idle_conns" json:"max_idle_conns"`       // 最大空闲连接数
	MaxOpenConns    int    `yaml:"max_open_conns" json:"max_open_conns"`       // 最大打开连接数
	ConnMaxLifetime int64  `yaml:"conn_max_lifetime" json:"conn_max_lifetime"` // 连接的最大生命周期, MySQL 默认 wait_timeout 是 8 小时，可设置为 1-4 小时
	DryRun          bool   `yaml:"dry_run" json:"dry_run"`                     // 是否启用DryRun, 打印sql, 但不真执行, 默认为false
}

func InitDbLink(dbLinkInfoList []DbLinkInfo) {
	DBs = make(map[string]DbInfo)
	for _, dbLinkInfo := range dbLinkInfoList {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbLinkInfo.User,
			dbLinkInfo.Password,
			dbLinkInfo.Host,
			dbLinkInfo.Port,
			dbLinkInfo.DbName,
		)
		db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
			DefaultTransactionTimeout: 10 * time.Second,
			DisableNestedTransaction:  true,
			DryRun:                    dbLinkInfo.DryRun,
			Logger:                    NewLogger(logger.Info),
			PrepareStmt:               true, // 预编译
		})
		if err != nil {
			panic(err)
		}

		// 回写DBs
		DBs[dbLinkInfo.DbName] = DbInfo{
			DbName: dbLinkInfo.DbName,
			Handle: db,
		}

		sqlDB, err := db.DB()
		if err != nil {
			panic(err)
		}

		// 设置连接池参数（从配置中读取，如果没有则使用默认值）
		maxIdleConns := dbLinkInfo.MaxIdleConns
		if maxIdleConns == 0 {
			maxIdleConns = 10 // 默认值
		}
		maxOpenConns := dbLinkInfo.MaxOpenConns
		if maxOpenConns == 0 {
			maxOpenConns = 100 // 默认值
		}
		connMaxLifetime := dbLinkInfo.ConnMaxLifetime
		if connMaxLifetime == 0 {
			connMaxLifetime = 4 // 默认值
		}

		sqlDB.SetMaxIdleConns(maxIdleConns)
		sqlDB.SetMaxOpenConns(maxOpenConns)
		sqlDB.SetConnMaxLifetime(time.Duration(connMaxLifetime) * time.Hour)

		// 数据迁移
		InitModels(db)
	}
}

// sql 日志记录配置
func NewLogger(level logger.LogLevel) logger.Interface {
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second, // 慢sql阈值
			LogLevel:                  level,       // 日志登记
			IgnoreRecordNotFoundError: false,       // 忽略记录器的ErrRecordNotFind错误
			ParameterizedQueries:      false,       // 不要在 SQL 日志中包含参数
			Colorful:                  false,       // 关闭颜色
		},
	)
}

// 获取数据库链接
func GetDb(model TableEngine) (*gorm.DB, error) {
	db, ok := DBs[model.DatabaseName()]
	if !ok {
		return nil, fmt.Errorf("数据库 %s 不存在", model.DatabaseName())
	}
	return db.Handle, nil
}

// 获取所有已连接的数据库信息
func GetLikeDbInfo() []DbInfo {
	var dbInfo []DbInfo
	for _, v := range DBs {
		dbInfo = append(dbInfo, v)
	}
	return dbInfo
}
