package model

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

const (
	ProviderTypeCustomOAuth = "custom_oauth"
	ProviderTypeSSOForward  = "sso_forward"
)

// UserOAuthBinding stores the binding relationship between users and custom OAuth providers
type UserOAuthBinding struct {
	Id             int       `json:"id" gorm:"primaryKey"`
	UserId         int       `json:"user_id" gorm:"not null;uniqueIndex:ux_user_provider_v2"`
	ProviderType   string    `json:"provider_type" gorm:"type:varchar(32);not null;default:'custom_oauth';uniqueIndex:ux_user_provider_v2;uniqueIndex:ux_provider_userid_v2"`
	ProviderId     int       `json:"provider_id" gorm:"not null;uniqueIndex:ux_user_provider_v2;uniqueIndex:ux_provider_userid_v2"`
	ProviderUserId string    `json:"provider_user_id" gorm:"type:varchar(256);not null;uniqueIndex:ux_provider_userid_v2"`
	CreatedAt      time.Time `json:"created_at"`
}

func (UserOAuthBinding) TableName() string {
	return "user_oauth_bindings"
}

// GetUserOAuthBindingsByUserId returns all OAuth bindings for a user
func GetUserOAuthBindingsByUserId(userId int) ([]*UserOAuthBinding, error) {
	var bindings []*UserOAuthBinding
	err := DB.Where("user_id = ?", userId).Find(&bindings).Error
	return bindings, err
}

func GetUserOAuthBinding(userId, providerId int) (*UserOAuthBinding, error) {
	var binding UserOAuthBinding
	if err := DB.Where("user_id = ? AND provider_id = ? AND provider_type = ?", userId, providerId, ProviderTypeCustomOAuth).First(&binding).Error; err != nil {
		return nil, err
	}
	return &binding, nil
}

func GetUserByOAuthBinding(providerId int, providerUserId string) (*User, error) {
	return GetUserByOAuthBindingWithType(ProviderTypeCustomOAuth, providerId, providerUserId)
}

func GetUserByOAuthBindingWithType(providerType string, providerId int, subject string) (*User, error) {
	var binding UserOAuthBinding
	if err := DB.Where("provider_type = ? AND provider_id = ? AND provider_user_id = ?", providerType, providerId, subject).First(&binding).Error; err != nil {
		return nil, err
	}
	var user User
	if err := DB.First(&user, binding.UserId).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func IsProviderUserIdTaken(providerId int, providerUserId string) bool {
	return IsProviderUserIdTakenByType(ProviderTypeCustomOAuth, providerId, providerUserId)
}

func IsProviderUserIdTakenByType(providerType string, providerId int, subject string) bool {
	var count int64
	err := DB.Model(&UserOAuthBinding{}).Where("provider_type = ? AND provider_id = ? AND provider_user_id = ?", providerType, providerId, subject).Count(&count).Error
	return err != nil || count > 0
}

func CreateUserOAuthBinding(binding *UserOAuthBinding) error {
	if binding.ProviderType == "" {
		binding.ProviderType = ProviderTypeCustomOAuth
	}
	if binding.UserId <= 0 || binding.ProviderId <= 0 || binding.ProviderUserId == "" || len(binding.ProviderUserId) > 256 {
		return errors.New("invalid OAuth binding")
	}
	if IsProviderUserIdTakenByType(binding.ProviderType, binding.ProviderId, binding.ProviderUserId) {
		return errors.New("this OAuth account is already bound to another user")
	}
	binding.CreatedAt = time.Now()
	return DB.Create(binding).Error
}

func CreateUserOAuthBindingWithTx(tx *gorm.DB, binding *UserOAuthBinding) error {
	if binding.ProviderType == "" {
		binding.ProviderType = ProviderTypeCustomOAuth
	}
	if binding.UserId <= 0 || binding.ProviderId <= 0 || binding.ProviderUserId == "" || len(binding.ProviderUserId) > 256 {
		return errors.New("invalid OAuth binding")
	}
	var count int64
	if err := tx.Model(&UserOAuthBinding{}).Where("provider_type = ? AND provider_id = ? AND provider_user_id = ?", binding.ProviderType, binding.ProviderId, binding.ProviderUserId).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("this OAuth account is already bound to another user")
	}
	binding.CreatedAt = time.Now()
	return tx.Create(binding).Error
}

func UpdateUserOAuthBinding(userId, providerId int, subject string) error {
	var existing UserOAuthBinding
	err := DB.Where("provider_type = ? AND provider_id = ? AND provider_user_id = ?", ProviderTypeCustomOAuth, providerId, subject).First(&existing).Error
	if err == nil && existing.UserId != userId {
		return errors.New("this OAuth account is already bound to another user")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	binding, err := GetUserOAuthBinding(userId, providerId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return CreateUserOAuthBinding(&UserOAuthBinding{UserId: userId, ProviderId: providerId, ProviderUserId: subject})
	}
	if err != nil {
		return err
	}
	return DB.Model(binding).Update("provider_user_id", subject).Error
}

func DeleteUserOAuthBinding(userId, providerId int) error {
	return DB.Where("user_id = ? AND provider_id = ? AND provider_type = ?", userId, providerId, ProviderTypeCustomOAuth).Delete(&UserOAuthBinding{}).Error
}

func DeleteSSOForwardOAuthBinding(userId, providerId int) error {
	return DB.Where("user_id = ? AND provider_id = ? AND provider_type = ?", userId, providerId, ProviderTypeSSOForward).Delete(&UserOAuthBinding{}).Error
}

func deleteUserOAuthBindingsByUserId(tx *gorm.DB, userId int) error {
	return tx.Where("user_id = ?", userId).Delete(&UserOAuthBinding{}).Error
}

func GetBindingCountByProviderId(providerId int) (int64, error) {
	var count int64
	err := DB.Model(&UserOAuthBinding{}).Where("provider_id = ? AND provider_type = ?", providerId, ProviderTypeCustomOAuth).Count(&count).Error
	return count, err
}

func GetSSOForwardBindingCount(providerId int) (int64, error) {
	var count int64
	err := DB.Model(&UserOAuthBinding{}).Where("provider_id = ? AND provider_type = ?", providerId, ProviderTypeSSOForward).Count(&count).Error
	return count, err
}

func migrateUserOAuthBindingTypes(db *gorm.DB) error {
	if err := db.Model(&UserOAuthBinding{}).Where("provider_type = ? OR provider_type IS NULL", "").Update("provider_type", ProviderTypeCustomOAuth).Error; err != nil {
		return err
	}
	for _, index := range []string{"ux_user_provider_v2", "ux_provider_userid_v2"} {
		if !db.Migrator().HasIndex(&UserOAuthBinding{}, index) {
			return errors.New("missing typed OAuth binding index: " + index)
		}
	}
	for _, index := range []string{"ux_user_provider", "ux_provider_userid"} {
		if db.Migrator().HasIndex(&UserOAuthBinding{}, index) {
			if err := db.Migrator().DropIndex(&UserOAuthBinding{}, index); err != nil {
				return err
			}
		}
	}
	return nil
}
