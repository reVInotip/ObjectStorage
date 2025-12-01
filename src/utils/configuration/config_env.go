package configuration

import (
	"os"
	"strconv"
)

func NewEnvConfig() *Config {
	return &Config {
		ListenPort: getEnvAsInt("LISTEN_PORT", 4545),
		ListenAddr: getEnv("LISTEN_ADDR", ""),
	}
}

func getEnv(key string, defaultVal string) *string {
    if value, exists := os.LookupEnv(key); exists {
		return &value
    }

    return &defaultVal
}

func getEnvAsInt(name string, defaultVal int) *int {
    valueStr := getEnv(name, "")
    if value, err := strconv.Atoi(*valueStr); err == nil {
		return &value
    }

    return &defaultVal
}