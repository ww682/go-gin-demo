package config

import (
	"gopkg.in/yaml.v3"
	"log"
	"os"
)

var AppConfig *Config

type ServiceConfig struct {
	Port      int `yaml:"port"`
	AdminProt int `yaml:"adminProt"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DbName   string `yaml:"dbName"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	Db       int    `yaml:"db"`
}

type Config struct {
	Service  ServiceConfig  `yaml:"service"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
}

func InitConfig(path string) {
	data, err := os.ReadFile(path) // 使用os.ReadFile替代已废弃的ioutil.ReadFile
	if err != nil {
		log.Fatalf("Failed to read config file: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("Failed to unmarshal config: %v", err)
	}

	AppConfig = &cfg
	log.Printf("Configuration loaded successfully from: %s", path)
}
