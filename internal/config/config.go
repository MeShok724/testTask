package config

type DbConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type AppConfig struct {
	Host string
	Port string
}

func LoadConfig() (*DbConfig, *AppConfig) {
	dbConfig := DbConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "postgres",
		Password: "postgres",
		DBName:   "subscribe_db",
	}
	appConfig := AppConfig{
		Host: "localhost",
		Port: "8080",
	}
	return &dbConfig, &appConfig
}