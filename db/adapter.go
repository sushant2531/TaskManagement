package db

import (
	"task-management/config"
	"task-management/dao"
	"task-management/models"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Accessor dao.Accessor

func Init() {
	dsn := viper.GetString(config.DatabaseURL)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Warn(err.Error())
		return
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Auto-migrate the schema
	if err := db.AutoMigrate(&models.Tasks{}); err != nil {
		log.Warn("Failed to auto-migrate database schema: ", err.Error())
	}

	Accessor = dao.GetAccessor(db)
}
