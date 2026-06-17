package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Redis   RedisConfig   `mapstructure:"redis"`
	MongoDB MongoDBConfig `mapstructure:"mongodb"`
	Game    GameConfig    `mapstructure:"game"`
}

type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type RedisConfig struct {
	Addr      string `mapstructure:"addr"`
	Password  string `mapstructure:"password"`
	DB        int    `mapstructure:"db"`
	KeyPrefix string `mapstructure:"key_prefix"`
}

type MongoDBConfig struct {
	URI                     string `mapstructure:"uri"`
	Database                string `mapstructure:"database"`
	BattleReportsCollection string `mapstructure:"battle_reports_collection"`
}

type GameConfig struct {
	MaxMatches      int           `mapstructure:"max_matches"`
	MatchTimeout    time.Duration `mapstructure:"match_timeout"`
	TurnTimeout     time.Duration `mapstructure:"turn_timeout"`
	MaxPlayersMatch int           `mapstructure:"max_players_per_match"`
}

var AppConfig *Config

func LoadConfig(path string) error {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", "10s")
	viper.SetDefault("server.write_timeout", "10s")

	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.key_prefix", "tss20:")

	viper.SetDefault("mongodb.uri", "mongodb://localhost:27017")
	viper.SetDefault("mongodb.database", "tss20")
	viper.SetDefault("mongodb.battle_reports_collection", "battle_reports")

	viper.SetDefault("game.max_matches", 100)
	viper.SetDefault("game.match_timeout", "3600s")
	viper.SetDefault("game.turn_timeout", "120s")
	viper.SetDefault("game.max_players_per_match", 2)

	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Warning: %v, using default config\n", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return err
	}

	AppConfig = &config
	return nil
}

func (c *ServerConfig) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
