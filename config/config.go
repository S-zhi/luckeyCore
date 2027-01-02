package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type StorageConfig struct {
	Root           string `yaml:"root"`
	BaiduRoot      string `yaml:"baidu_root"`
	OtherLocalRoot string `yaml:"other_local_root"`
}

type SSHConfig struct {
	KnownHosts            string `yaml:"known_hosts"`
	InsecureIgnoreHostKey bool   `yaml:"insecure_ignore_host_key"`
}

type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
}

type Config struct {
	Storage  StorageConfig  `yaml:"storage"`
	SSH      SSHConfig      `yaml:"ssh"`
	CORS     CORSConfig     `yaml:"cors"`
	Server   ServerConfig   `yaml:"server"`
	DB       DBConfig       `yaml:"db"`
	Redis    RedisConfig    `yaml:"redis"`
	BaiduPan BaiduPanConfig `yaml:"baidu_pan"`
	Log      LogConfig      `yaml:"log"`
}

type LogConfig struct {
	Path string `yaml:"path"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type DBConfig struct {
	Driver   string `yaml:"driver"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type BaiduPanConfig struct {
	AccessToken string `yaml:"access_token"`
	IsSVIP      bool   `yaml:"is_svip"`
	LogPath     string `yaml:"log_path"`
}

var AppConfig *Config

func InitConfig() error {
	cfg, err := loadConfig(os.LookupEnv)
	if err != nil {
		return err
	}
	AppConfig = cfg
	return nil
}

func loadConfig(lookup func(string) (string, bool)) (*Config, error) {
	cfg := &Config{
		Server:   ServerConfig{Port: 8080},
		DB:       DBConfig{Driver: "mysql", Host: "127.0.0.1", Port: 3306, User: "lucky", DBName: "luckydb"},
		Redis:    RedisConfig{Host: "127.0.0.1", Port: 6379},
		Storage:  StorageConfig{Root: "."},
		Log:      LogConfig{Path: "logs/server.log"},
		BaiduPan: BaiduPanConfig{LogPath: "logs/baiduPanSDK.log"},
	}
	path, _ := lookup("LUCKEY_CONFIG_PATH")
	if path == "" {
		path = DefaultConfigFilePath
	}
	data, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err):
		log.Printf("配置文件 %s 不存在，使用默认值和环境变量", path)
	case err != nil:
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	default:
		if err := yaml.Unmarshal(data, cfg); err != nil {
			// YAML type errors can include values from secret fields.
			return nil, fmt.Errorf("解析配置文件 %s 失败，请检查 YAML 语法和字段类型", path)
		}
	}

	// Prefer project-specific names before any generic aliases.
	env := func(names ...string) (string, string) {
		for _, prefix := range []string{"LUCKEY_", ""} {
			for _, name := range names {
				if value, ok := lookup(prefix + name); ok {
					return prefix + name, value
				}
			}
		}
		return "", ""
	}
	set := func(dst *string, names ...string) {
		if key, value := env(names...); key != "" {
			*dst = value
		}
	}
	set(&cfg.DB.Driver, "DB_DRIVER")
	set(&cfg.DB.Host, "DB_HOST", "MYSQL_HOST")
	set(&cfg.DB.User, "DB_USER", "MYSQL_USER")
	set(&cfg.DB.Password, "DB_PASSWORD", "MYSQL_PASSWORD")
	set(&cfg.DB.DBName, "DB_NAME", "DB_DATABASE", "MYSQL_DATABASE", "MYSQL_DB")
	set(&cfg.Redis.Host, "REDIS_HOST")
	set(&cfg.Redis.Password, "REDIS_PASSWORD")
	set(&cfg.Storage.Root, "STORAGE_ROOT")
	set(&cfg.Storage.BaiduRoot, "STORAGE_BAIDU_ROOT")
	set(&cfg.Storage.OtherLocalRoot, "STORAGE_OTHER_LOCAL_ROOT")
	set(&cfg.SSH.KnownHosts, "SSH_KNOWN_HOSTS")
	set(&cfg.BaiduPan.AccessToken, "BAIDU_ACCESS_TOKEN")
	set(&cfg.BaiduPan.LogPath, "BAIDU_LOG_PATH")
	set(&cfg.Log.Path, "LOG_PATH")
	for _, field := range []struct {
		dst   *int
		names []string
	}{
		{&cfg.Server.Port, []string{"SERVER_PORT", "PORT"}},
		{&cfg.DB.Port, []string{"DB_PORT", "MYSQL_PORT"}},
		{&cfg.Redis.Port, []string{"REDIS_PORT"}},
	} {
		key, value := env(field.names...)
		if key == "" {
			continue
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("%s must be a port from 1 to 65535", key)
		}
		*field.dst = n
	}
	if key, value := env("REDIS_DB"); key != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%s must be a non-negative integer", key)
		}
		cfg.Redis.DB = n
	}
	for name, dst := range map[string]*bool{
		"SSH_INSECURE_IGNORE_HOST_KEY": &cfg.SSH.InsecureIgnoreHostKey,
		"BAIDU_IS_SVIP":                &cfg.BaiduPan.IsSVIP,
	} {
		if key, value := env(name); key != "" {
			b, err := strconv.ParseBool(value)
			if err != nil {
				return nil, fmt.Errorf("%s must be a boolean", key)
			}
			*dst = b
		}
	}
	if key, value := env("CORS_ALLOWED_ORIGINS"); key != "" {
		cfg.CORS.AllowedOrigins = nil
		for _, origin := range strings.Split(value, ",") {
			if origin = strings.TrimSpace(origin); origin != "" {
				cfg.CORS.AllowedOrigins = append(cfg.CORS.AllowedOrigins, origin)
			}
		}
	}
	cfg.Storage.Root, err = filepath.Abs(cfg.Storage.Root)
	if err != nil {
		return nil, fmt.Errorf("resolve storage.root: %w", err)
	}
	return cfg, nil
}

func InitDeploy() {
	// 初始化配置文件
	if err := InitConfig(); err != nil {
		log.Fatalf("初始化配置失败：%v", err)
	}
	// 初始化日志文件
	InitLogger()
	// 初始化 Mysql数据库
	if err := InitDB(); err != nil {
		log.Fatalf("初始化数据库失败：%v", err)
	}

	// 初始化 Redis数据库
	if err := InitRedis(); err != nil {
		log.Fatalf("初始化Redis失败：%v", err)
	}

}
