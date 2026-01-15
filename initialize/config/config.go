package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/GoMateoGo/gen_db_excel/initialize/core/gormx"

	"gopkg.in/yaml.v3"
)

var Ptr *Config

type Config struct {
	Server Server             `yaml:"server"`
	DB     []gormx.DbLinkInfo `yaml:"db"`
}

type Server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

func InitConfig(filePath string) {
	f, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("读取配置文件失败: %v", err)
	}

	var config Config
	if err = yaml.Unmarshal(f, &config); err != nil {
		log.Fatalf("解析配置文件失败: %v", err)
	}

	jsonData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Fatalf("序列化配置文件失败: %v", err)
	}
	fmt.Println("--------------------------------")
	fmt.Println("加载配置文件:")
	fmt.Println("--------------------------------")
	fmt.Println(string(jsonData))
	fmt.Println("--------------------------------")
	fmt.Println("加载配置文件完成")
	fmt.Println("--------------------------------")

	Ptr = &config
}
