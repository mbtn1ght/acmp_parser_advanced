package config

type Config struct {
	Port string
}

func New() (Config, error) {
	var config Config
	config.Port = "8080"

	return config, nil
}
