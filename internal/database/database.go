package database

import (
	"go-auth/models"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func New() *Service {
	var (
		database = os.Getenv("DB_DATABASE")
		password = os.Getenv("DB_PASSWORD")
		username = os.Getenv("DB_USERNAME")
		port     = os.Getenv("DB_PORT")
		host     = os.Getenv("DB_HOST")
	)

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s",
		host,
		username,
		password,
		database,
		port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database: ", err)
	}

	s := &Service{db: db}

	return s
}

func (s *Service) CreateUser(user *models.User) error {
	return s.db.Create(user).Error
}

func (s *Service) FindUserById(id string) (*models.User, error) {
	var user models.User
	tx := s.db.First(&user, "id = ?", id)
	return &user, tx.Error
}

func (s *Service) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	tx := s.db.First(&user, "email = ?", email)
	return &user, tx.Error
}
