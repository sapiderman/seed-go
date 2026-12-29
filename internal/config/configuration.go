package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds runtime settings, read from environment variables.
type Config struct {
	App struct {
		Version string
	}
	Server struct {
		Host           string
		Port           string
		LogLevel       string
		WriteTimeout   int
		ReadTimeout    int
		RequestTimeout int
	}
	PSQL struct {
		DBName string
		User   string
		Pass   string
		Host   string
		Port   string
	}
	JWT struct {
		AccessKey  string
		RefreshKey string
	}
}

// C is the loaded configuration.
var C Config

// Load reads configuration from environment variables into C.
func Load() error {
	C = Config{}
	C.App.Version = getenv("APP_VERSION", "0.0.1")

	C.Server.Host = getenv("SERVER_HOST", "localhost")
	C.Server.Port = getenv("SERVER_PORT", "7001")
	C.Server.LogLevel = getenv("SERVER_LOG_LEVEL", "debug")
	var err error
	if C.Server.WriteTimeout, err = getenvInt("SERVER_TIMEOUT_WRITE", 15); err != nil {
		return err
	}
	if C.Server.ReadTimeout, err = getenvInt("SERVER_TIMEOUT_READ", 15); err != nil {
		return err
	}
	if C.Server.RequestTimeout, err = getenvInt("SERVER_REQUEST_TIMEOUT", 30); err != nil {
		return err
	}

	C.PSQL.DBName = getenv("PSQL_DBNAME", "mydb")
	C.PSQL.User = getenv("PSQL_USER", "seeduser")
	C.PSQL.Pass = getenv("PSQL_PASS", "seeduser123")
	C.PSQL.Host = getenv("PSQL_HOST", "localhost")
	C.PSQL.Port = getenv("PSQL_PORT", "5432")

	C.JWT.AccessKey = getenv("JWT_ACCESSKEY", "sample_key")
	C.JWT.RefreshKey = getenv("JWT_REFRESHKEY", "sample_key")

	return nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config %s: %w", key, err)
	}
	return n, nil
}
