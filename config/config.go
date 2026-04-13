package config

import (
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	App       AppConfig
	DB        DBConfig
	Redis     RedisConfig
	JWT       JWTConfig
	RateLimit RateLimitConfig
}

type AppConfig struct {
	Env  string `envconfig:"APP_ENV"  default:"development"`
	Port string `envconfig:"APP_PORT" default:"8080"`
	Name string `envconfig:"APP_NAME" default:"my-api"`
}

type DBConfig struct {
	Host            string        `envconfig:"DB_HOST"                     required:"true"`
	Port            string        `envconfig:"DB_PORT"                     default:"5432"`
	User            string        `envconfig:"DB_USER"                     required:"true"`
	Password        string        `envconfig:"DB_PASSWORD"                 required:"true"`
	Name            string        `envconfig:"DB_NAME"                     required:"true"`
	SSLMode         string        `envconfig:"DB_SSLMODE"                  default:"disable"`
	MaxOpenConns    int           `envconfig:"DB_MAX_OPEN_CONNS"           default:"25"`
	MaxIdleConns    int           `envconfig:"DB_MAX_IDLE_CONNS"           default:"5"`
	ConnMaxLifetime time.Duration `envconfig:"DB_CONN_MAX_LIFETIME_MINUTES" default:"15m"`
}

type RedisConfig struct {
	Host     string `envconfig:"REDIS_HOST"     default:"localhost"`
	Port     string `envconfig:"REDIS_PORT"     default:"6379"`
	Password string `envconfig:"REDIS_PASSWORD" default:""`
	DB       int    `envconfig:"REDIS_DB"       default:"0"`
}

type JWTConfig struct {
	Secret           string        `envconfig:"JWT_SECRET"                         required:"true"`
	AccessTTL        time.Duration `envconfig:"JWT_ACCESS_TTL_MINUTES"             default:"15m"`
	RefreshTTL       time.Duration `envconfig:"JWT_REFRESH_TTL_DAYS"               default:"168h"`
	PasswordResetTTL time.Duration `envconfig:"JWT_PASSWORD_RESET_TTL_MINUTES"     default:"60m"`
}

type RateLimitConfig struct {
	RPS   int `envconfig:"RATE_LIMIT_RPS"   default:"100"`
	Burst int `envconfig:"RATE_LIMIT_BURST" default:"20"`
}

func Load() (*Config, error) {
	// Tidak error jika .env tidak ada (production pakai env langsung)
	_ = godotenv.Load()

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
