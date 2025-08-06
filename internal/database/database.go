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

	return &Service{db: db}
}

func (s *Service) CreateUser(user *models.User) error {
	return s.db.Create(user).Error
}

func (s *Service) FindUserById(id string) (models.User, error) {
	userPtr := &models.User{}
	err := s.db.First(userPtr, id).Error
	return *userPtr, err
}

func (s *Service) FindUserByEmail(email string) (models.User, error) {
	userPtr := &models.User{}
	err := s.db.First(userPtr, "email = ?", email).Error
	return *userPtr, err
}

func (s *Service) GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := s.db.Find(&users).Error
	return users, err
}

func (s *Service) UpdateUser(user models.User) (models.User, error) {
	if err := s.db.First(&user, user.ID).Error; err != nil {
		return user, err
	}
	return user, s.db.Model(&user).Updates(&user).Error
}

func (s *Service) DeleteUser(user models.User) (models.User, error) {
	if err := s.db.First(&user, user.ID).Error; err != nil {
		return user, err
	}
	return user, s.db.Delete(&user).Error
}
