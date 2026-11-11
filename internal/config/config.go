package config

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Config struct {
	AppEnv            string `env:"APP_ENV" envDefault:"dev"`
	Port              int    `env:"PORT" envDefault:"8000"`
	DbHost            string `env:"DB_HOST,required"`
	DbPort            int    `env:"DB_PORT" envDefault:"5432"`
	DbUser            string `env:"DB_USER,required"`
	DbPassword        string `env:"DB_PASSWORD,required"`
	DbName            string `env:"DB_NAME,required"`
	TestAppURL        string `env:"DB_NAME,required"`
	RedisPassword     string `env:"REDIS_PASSWORD,required"`
	RedisUser         string `env:"REDIS_USER,required"`
	RedisUserPassword string `env:"REDIS_USER_PASSWORD,required"`
	RedisPort         string `env:"REDIS_PORT,required"`
	RedisHost         string `env:"REDIS_HOST,required"`
}

func (c *Config) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DbUser, c.DbPassword),
		Host:     fmt.Sprintf("%s:%d", c.DbHost, c.DbPort),
		Path:     c.DbName,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

var (
	Env    *Config
	once   sync.Once
	err_do error
)

// Once.Do Гаранитирует что выполнится единожды
func Load() (*Config, error) {
	once.Do(func() {
		var c Config
		scan(&c)
		Env = &c
	})

	return Env, err_do
}

func scan(c *Config) {
	file, err := os.Open(".env")
	if err != nil {
		err_do = err
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		str := strings.TrimSpace(scanner.Text())
		if str == "" || strings.HasPrefix(str, "#") {
			continue
		}

		key, value, found := strings.Cut(str, "=")
		if !found {
			continue
		}

		if err := bind(strings.TrimSpace(key), strings.TrimSpace(value), c); err != nil {
			err_do = err
			break
		}
	}

	if err := scanner.Err(); err != nil {
		err_do = err
	}
}

func bind(key, value string, c *Config) error {
	switch key {
	case "APP_ENV":
		c.AppEnv = value

	case "PORT":
		port, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.Port = port

	case "DB_HOST":
		c.DbHost = value

	case "DB_PORT":
		dbPort, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.DbPort = dbPort

	case "DB_USER":
		c.DbUser = value

	case "DB_PASSWORD":
		c.DbPassword = value

	case "DB_NAME":
		c.DbName = value

	case "TEST_APP_URL":
		c.TestAppURL = value

	case "REDIS_PASSWORD":
		c.RedisPassword = value

	case "REDIS_USER":
		c.RedisUser = value

	case "REDIS_USER_PASSWORD":
		c.RedisUserPassword = value

	case "REDIS_PORT":
		c.RedisPort = value

	case "REDIS_HOST":
		c.RedisHost = value
	}

	return nil
}
