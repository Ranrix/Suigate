package setting

import (
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"sui-admin/pkg/dotenv"

	"gopkg.in/ini.v1"
)

var (
	Cfg        *ini.File
	ConfigPath string

	RunMode string

	HTTPPort     int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	PageSize  int
	JwtSecret string

	BackDir     string
	Database    DatabaseConfig
	DatabaseLog bool
)

type DatabaseConfig struct {
	Type        string
	Name        string
	User        string
	Password    string
	Host        string
	Port        string
	SSLMode     string
	TablePrefix string
	RedisAddr   string
	RedisPass   string
	RedisDB     int
}

func init() {
	if err := dotenv.LoadFile(dotenv.FilePath()); err != nil {
		log.Fatalf("Fail to load Admin environment: %v", err)
	}
	var err error
	configPath := strings.TrimSpace(os.Getenv("ADMIN_CONFIG_PATH"))
	if configPath == "" {
		configPath = "config/app.ini"
	}
	if absolutePath, absErr := filepath.Abs(configPath); absErr == nil {
		ConfigPath = absolutePath
	} else {
		ConfigPath = configPath
	}
	Cfg, err = ini.Load(configPath)
	if err != nil {
		log.Fatalf("Fail to parse Admin config %q: %v", configPath, err)
	}

	LoadBase()
	LoadServer()
	LoadApp()
	LoadDatabase()
	LoadBackup()
}

func LoadBase() {
	RunMode = Cfg.Section("").Key("RUN_MODE").MustString("release")
}

func LoadServer() {
	sec, err := Cfg.GetSection("server")
	if err != nil {
		log.Fatalf("Fail to get section 'server': %v", err)
	}

	HTTPPort = sec.Key("HTTP_PORT").MustInt(2027)
	ReadTimeout = time.Duration(sec.Key("READ_TIMEOUT").MustInt(60)) * time.Second
	WriteTimeout = time.Duration(sec.Key("WRITE_TIMEOUT").MustInt(60)) * time.Second
}

func LoadApp() {
	sec, err := Cfg.GetSection("app")
	if err != nil {
		log.Fatalf("Fail to get section 'app': %v", err)
	}

	JwtSecret = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	if len([]byte(JwtSecret)) < 32 {
		log.Fatal("JWT_SECRET must be set via the environment with at least 32 bytes")
	}
	PageSize = sec.Key("PAGE_SIZE").MustInt(10)
}

func LoadDatabase() {
	sec, err := Cfg.GetSection("database")
	if err != nil {
		log.Fatalf("Fail to get section 'database': %v", err)
	}

	dbType := strings.ToLower(strings.TrimSpace(sec.Key("TYPE").MustString("postgres")))
	defaultPort := map[string]string{"mysql": "3306", "postgres": "5432"}[dbType]
	if defaultPort == "" {
		log.Fatalf("unsupported database TYPE %q (only mysql or postgres)", dbType)
	}
	port := strings.TrimSpace(sec.Key("PORT").MustString(defaultPort))
	if parsed, parseErr := strconv.Atoi(port); parseErr != nil || parsed <= 0 {
		log.Fatal("database port must be a positive integer")
	}

	Database = DatabaseConfig{
		Type:        dbType,
		Name:        strings.TrimSpace(sec.Key("NAME").String()),
		User:        strings.TrimSpace(sec.Key("USER").String()),
		Password:    os.Getenv("POSTGRES_PASSWORD"),
		Host:        strings.TrimSpace(sec.Key("HOST").String()),
		Port:        port,
		SSLMode:     strings.TrimSpace(sec.Key("SSLMODE").MustString("require")),
		TablePrefix: strings.TrimSpace(sec.Key("TABLE_PREFIX").String()),
		RedisAddr:   strings.TrimSpace(sec.Key("RDBHOST").String()),
		RedisPass:   os.Getenv("REDIS_PASSWORD"),
		RedisDB:     sec.Key("RDBDB").MustInt(0),
	}
	if Database.Name == "" || Database.User == "" || Database.Host == "" || Database.TablePrefix == "" {
		log.Fatal("database NAME, USER, HOST, and TABLE_PREFIX must be configured in config/app.ini")
	}
	DatabaseLog = false
}

func LoadBackup() {
	sec, err := Cfg.GetSection("backup")
	if err != nil {
		log.Fatalf("Fail to get section 'backup': %v", err)
	}
	BackDir = sec.Key("DIR").String()
}
