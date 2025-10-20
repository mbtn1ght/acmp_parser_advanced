package config

type Config struct {
	Port string
}

func New() (Config, error) {
	var config Config
	config.Port = "8080"

	//err := godotenv.Load(".env")
	//if err != nil {
	//	return config, fmt.Errorf("godotenv.Load: %w", err)
	//}
	//
	//err = envconfig.Process("", &config)
	//if err != nil {
	//	return config, fmt.Errorf("envconfig.Process: %w", err)
	//}

	return config, nil
}
