package model

type TableComment struct {
	ID      uint   `gorm:"primarykey"`
	Table   string `gorm:"null;unique"` // 表名
	Comment string `gorm:"not null"`    // 表描述
}

func (*TableComment) TableName() string {
	return "table_comment"
}

func (*TableComment) DatabaseName() string {
	return "db_name" // 数据库名
}
