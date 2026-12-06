package repositories

import (
	"context"

	"coe-seating/backend/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	return &UserRepository{db: tx}
}

func (r *UserRepository) FindByID(ctx context.Context, id uint64) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail deliberately includes inactive users so Login can return the
// same generic 401 for a soft-deleted account and a wrong password.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) ListStudents(ctx context.Context, search string) ([]models.User, error) {
	var users []models.User
	query := r.db.WithContext(ctx).
		Where("role = ? AND status = ?", models.RoleStudent, models.StatusActive).
		Order("name ASC, id ASC")
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("(name LIKE ? OR email LIKE ?)", like, like)
	}
	err := query.Find(&users).Error
	return users, err
}

func (r *UserRepository) ListInvigilators(ctx context.Context, search string) ([]models.User, error) {
	var users []models.User
	query := r.db.WithContext(ctx).
		Where("role = ? AND status = ?", models.RoleInvigilator, models.StatusActive).
		Order("name ASC, id ASC")
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("(name LIKE ? OR email LIKE ?)", like, like)
	}
	err := query.Find(&users).Error
	return users, err
}

func (r *UserRepository) FindActiveStudentsByIDs(ctx context.Context, ids []uint64) ([]models.User, error) {
	var users []models.User
	if len(ids) == 0 {
		return users, nil
	}
	err := r.db.WithContext(ctx).
		Where("id IN ? AND role = ? AND status = ?", ids, models.RoleStudent, models.StatusActive).
		Find(&users).Error
	return users, err
}
