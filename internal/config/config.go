package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

type MySQLConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
}

type DatabaseConfig struct {
	Driver string      `yaml:"driver"`
	DSN    string      `yaml:"dsn"`
	MySQL  MySQLConfig `yaml:"mysql"`
}

type Config struct {
	Env        string `yaml:"env"`
	HTTPServer `yaml:"http"`
	Database   DatabaseConfig `yaml:"database"`
}

func ConfigLoad() *Config {

	cfgPath := os.Getenv("CONFIG_PATH")

	if cfgPath == "" {
		flags := flag.String("config", "", "config file path")
		flag.Parse()
		cfgPath = *flags

		if cfgPath == "" {
			log.Fatal("config file path not found")
		}
	}

	var cfg Config
	err := cleanenv.ReadConfig(cfgPath, &cfg)
	if err != nil {
		log.Fatal("failed to read config:", err)
	}

	if value, ok := os.LookupEnv("MYSQL_HOST"); ok {
		cfg.Database.MySQL.Host = value
	}
	if value, ok := os.LookupEnv("MYSQL_PORT"); ok {
		cfg.Database.MySQL.Port = value
	}
	if value, ok := os.LookupEnv("MYSQL_USER"); ok {
		cfg.Database.MySQL.User = value
	}
	if value, ok := os.LookupEnv("MYSQL_PASSWORD"); ok {
		cfg.Database.MySQL.Password = value
	}
	if value, ok := os.LookupEnv("MYSQL_DATABASE"); ok {
		cfg.Database.MySQL.Database = value
	}

	return &cfg
}
