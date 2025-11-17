package config

const (
	LOGGER_ZAP = "zap"
)
const (
	ENV_DEV  = "dev"
	ENV_PROD = "prod"
)
const (
	DB_POSTGRES = "postgres"
	DB_SQLITE   = "sqlite"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DBConfig
	Logging  LogConfig
}

type AppConfig struct {
	Name    string
	Env     string
	Version string
}

type HTTPConfig struct {
	Host string
	Port string
}

type DBConfig struct {
	Database string
	Driver   string
	DSN      string
}

type LogConfig struct {
	Logger string
	Level  string
}
