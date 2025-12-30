package postgres

import (
	"subsribe-project/internal/config"
	"subsribe-project/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDb(cnf *config.DbConfig) (*gorm.DB) {
	dsn := "host=" + cnf.Host +
		" user=" + cnf.User +
		" password=" + cnf.Password +
		" dbname=" + cnf.DBName +
		" port=" + cnf.Port +
		" sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
        panic("failed to connect database")
    }
	db.AutoMigrate(&model.Subscription{})
	return db
}