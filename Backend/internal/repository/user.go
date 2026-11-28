package repository

import (
	"gorm.io/gorm"

	"lab-booking/internal/model"
)

type UserRepository interface {
	CariByEmail(email string) (*model.User, error)
	CariByID(id uint) (*model.User, error)
	Buat(u *model.User) error
	Ubah(u *model.User) error
}

type userRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository { return &userRepository{db} }

func (r *userRepository) CariByEmail(email string) (*model.User, error) {
	var u model.User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) CariByID(id uint) (*model.User, error) {
	var u model.User
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) Buat(u *model.User) error { return r.db.Create(u).Error }

func (r *userRepository) Ubah(u *model.User) error { return r.db.Save(u).Error }