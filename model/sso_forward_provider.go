package model

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

type SSOForwardProvider struct {
	Id                  int       `json:"id" gorm:"primaryKey"`
	Name                string    `json:"name" gorm:"type:varchar(64);not null"`
	Slug                string    `json:"slug" gorm:"type:varchar(64);uniqueIndex;not null"`
	Icon                string    `json:"icon" gorm:"type:varchar(128)"`
	Enabled             bool      `json:"enabled"`
	SsoForwardUrl       string    `json:"sso_forward_url" gorm:"type:varchar(512);not null"`
	TargetServer        string    `json:"server" gorm:"column:server;type:varchar(128);not null"`
	CheckTokenUrl       string    `json:"check_token_url" gorm:"type:varchar(512);not null"`
	UserIdField         string    `json:"user_id_field" gorm:"type:varchar(128)"`
	UsernameField       string    `json:"username_field" gorm:"type:varchar(128)"`
	DisplayNameField    string    `json:"display_name_field" gorm:"type:varchar(128)"`
	EmailField          string    `json:"email_field" gorm:"type:varchar(128)"`
	AccessPolicy        string    `json:"access_policy" gorm:"type:text"`
	AccessDeniedMessage string    `json:"access_denied_message" gorm:"type:varchar(512)"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (SSOForwardProvider) TableName() string { return "sso_forward_providers" }

func validateSSOForwardProvider(p *SSOForwardProvider) error {
	p.Slug = strings.ToLower(strings.TrimSpace(p.Slug))
	if p.Name == "" || len(p.Name) > 64 || p.Slug == "" || len(p.Slug) > 64 || p.TargetServer == "" || len(p.TargetServer) > 128 || len(p.Icon) > 128 || len(p.AccessDeniedMessage) > 512 {
		return errors.New("invalid provider configuration")
	}
	for _, ch := range p.Slug {
		if ch != '-' && (ch < 'a' || ch > 'z') && (ch < '0' || ch > '9') {
			return errors.New("invalid provider slug")
		}
	}
	allowHTTP := common.GetEnvOrDefaultBool("SSO_FORWARD_ALLOW_HTTP", false)
	for _, raw := range []string{p.SsoForwardUrl, p.CheckTokenUrl} {
		if len(raw) > 512 {
			return errors.New("invalid provider URL")
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
			return errors.New("invalid provider URL")
		}
		host := u.Hostname()
		ip := net.ParseIP(host)
		if u.Scheme != "https" && !(u.Scheme == "http" && (allowHTTP || strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback())) {
			return errors.New("provider URL must use HTTPS outside loopback unless SSO_FORWARD_ALLOW_HTTP is enabled")
		}
	}
	if p.UserIdField == "" {
		p.UserIdField = "user_id"
	}
	if p.UsernameField == "" {
		p.UsernameField = "username"
	}
	if p.DisplayNameField == "" {
		p.DisplayNameField = "display_name"
	}
	if p.EmailField == "" {
		p.EmailField = "email"
	}
	for _, field := range []string{p.UserIdField, p.UsernameField, p.DisplayNameField, p.EmailField} {
		if len(field) > 128 || field == "" || strings.HasPrefix(field, ".") || strings.HasSuffix(field, ".") || strings.Contains(field, "..") {
			return errors.New("invalid field mapping")
		}
		for _, ch := range field {
			if ch != '.' && ch != '_' && ch != '-' && (ch < 'a' || ch > 'z') && (ch < 'A' || ch > 'Z') && (ch < '0' || ch > '9') {
				return errors.New("invalid field mapping")
			}
		}
	}
	if strings.TrimSpace(p.AccessPolicy) != "" {
		var policy accessPolicyPayload
		if err := common.UnmarshalJsonStr(p.AccessPolicy, &policy); err != nil {
			return err
		}
		if err := validateAccessPolicyPayload(&policy); err != nil {
			return err
		}
	}
	return nil
}

func GetAllSSOForwardProviders() ([]*SSOForwardProvider, error) {
	var providers []*SSOForwardProvider
	err := DB.Order("id asc").Find(&providers).Error
	return providers, err
}

func GetEnabledSSOForwardProviders() ([]*SSOForwardProvider, error) {
	var providers []*SSOForwardProvider
	err := DB.Where("enabled = ?", true).Order("id asc").Find(&providers).Error
	return providers, err
}

func GetSSOForwardProviderBySlug(slug string) (*SSOForwardProvider, error) {
	var p SSOForwardProvider
	err := DB.Where("slug = ?", slug).First(&p).Error
	return &p, err
}

func GetSSOForwardProviderById(id int) (*SSOForwardProvider, error) {
	var p SSOForwardProvider
	err := DB.First(&p, id).Error
	return &p, err
}

func CreateSSOForwardProvider(p *SSOForwardProvider) error {
	if err := validateSSOForwardProvider(p); err != nil {
		return err
	}
	return DB.Create(p).Error
}

func UpdateSSOForwardProvider(p *SSOForwardProvider) error {
	if err := validateSSOForwardProvider(p); err != nil {
		return err
	}
	return DB.Save(p).Error
}

func DeleteSSOForwardProvider(id int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&UserOAuthBinding{}).Where("provider_type = ? AND provider_id = ?", ProviderTypeSSOForward, id).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return errors.New("provider has user bindings")
		}
		return tx.Delete(&SSOForwardProvider{}, id).Error
	})
}
