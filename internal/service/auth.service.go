package service

import (
	"errors"
	models "tipes/internal/model"
	"tipes/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	CheckNewUser(email, noTelephone string) (bool, error)
	Register(user models.User) error
	Login(email, password string) (*models.User, error)
}

type authService struct {
	repo repository.AuthRepository
}

func NewAuthService(repo repository.AuthRepository) AuthService {
	return &authService{repo}
}

func (s *authService) CheckNewUser(email, noTelephone string) (bool, error) {
	_, err := s.repo.FindUser(email, noTelephone)

	if errors.Is(err, gorm.ErrRecordNotFound) { // pengecekan selesai & user BELUM ADA
		return true, nil
	}
	if err == nil { // user SUDAH ADA
		return false, nil
	}
	return false, err // error lain (DB / koneksi / query)
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	return string(bytes), err
}
func (s *authService) Validate(user models.User) (bool, []error) {
	var errs []error
	if user.Name == "" {
		errs = append(errs, errors.New("Masukan Name"))
	}
	if user.Email == "" {
		errs = append(errs, errors.New("Masukan Email"))
	}
	if user.NoTelephone == "" {
		errs = append(errs, errors.New("Masukan No Telephone"))
	}
	if user.Password == "" {
		errs = append(errs, errors.New("Masukan Password"))
	}

	if len(errs) != 0 {
		return false, errs
	}
	return true, nil
}

func (s *authService) Register(user models.User) error {
	var valid, errv = s.Validate(user)
	if !valid {
		return errors.Join(errv...)
	}
	var hash, errh = HashPassword(user.Password)
	if errh != nil {
		return errh
	}
	user.Password = hash
	return s.repo.Create(user)
}
func (s *authService) Login(identifier, password string) (*models.User, error) {
	user, err := s.repo.FindUser(identifier, identifier)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("Email atau Password Salah")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, errors.New("Email atau Password Salah")
	}
	return &user, nil
}
