package controller

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"gorm.io/gorm"
)

const ssoForwardFlowCookie = "sso_forward_flow"
const ssoForwardMaxTokenLength = 2048
const ssoForwardMaxResponseBytes = 1 << 20

func ssoForwardCookie(c *gin.Context, state string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: ssoForwardFlowCookie, Value: state, Path: "/api/sso-forward/", MaxAge: maxAge,
		HttpOnly: true, Secure: common.SessionCookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func GetSSOForwardProviders(c *gin.Context) {
	providers, err := model.GetAllSSOForwardProviders()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": providers})
}

func GetSSOForwardProvider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid provider id")
		return
	}
	provider, err := model.GetSSOForwardProviderById(id)
	if err != nil {
		common.ApiErrorMsg(c, "provider not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": provider})
}

func CreateSSOForwardProvider(c *gin.Context) {
	var provider model.SSOForwardProvider
	if err := c.ShouldBindJSON(&provider); err != nil {
		common.ApiErrorMsg(c, "invalid request")
		return
	}
	provider.Id = 0
	if err := model.CreateSSOForwardProvider(&provider); err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": provider})
}

func UpdateSSOForwardProvider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid provider id")
		return
	}
	provider, err := model.GetSSOForwardProviderById(id)
	if err != nil {
		common.ApiErrorMsg(c, "provider not found")
		return
	}
	var update struct {
		Name                *string `json:"name"`
		Slug                *string `json:"slug"`
		Icon                *string `json:"icon"`
		Enabled             *bool   `json:"enabled"`
		SsoForwardUrl       *string `json:"sso_forward_url"`
		TargetServer        *string `json:"server"`
		CheckTokenUrl       *string `json:"check_token_url"`
		UserIdField         *string `json:"user_id_field"`
		UsernameField       *string `json:"username_field"`
		DisplayNameField    *string `json:"display_name_field"`
		EmailField          *string `json:"email_field"`
		AccessPolicy        *string `json:"access_policy"`
		AccessDeniedMessage *string `json:"access_denied_message"`
	}
	if err := c.ShouldBindJSON(&update); err != nil {
		common.ApiErrorMsg(c, "invalid request")
		return
	}
	if update.Name != nil {
		provider.Name = *update.Name
	}
	if update.Slug != nil {
		provider.Slug = *update.Slug
	}
	if update.Icon != nil {
		provider.Icon = *update.Icon
	}
	if update.Enabled != nil {
		provider.Enabled = *update.Enabled
	}
	if update.SsoForwardUrl != nil {
		provider.SsoForwardUrl = *update.SsoForwardUrl
	}
	if update.TargetServer != nil {
		provider.TargetServer = *update.TargetServer
	}
	if update.CheckTokenUrl != nil {
		provider.CheckTokenUrl = *update.CheckTokenUrl
	}
	if update.UserIdField != nil {
		provider.UserIdField = *update.UserIdField
	}
	if update.UsernameField != nil {
		provider.UsernameField = *update.UsernameField
	}
	if update.DisplayNameField != nil {
		provider.DisplayNameField = *update.DisplayNameField
	}
	if update.EmailField != nil {
		provider.EmailField = *update.EmailField
	}
	if update.AccessPolicy != nil {
		provider.AccessPolicy = *update.AccessPolicy
	}
	if update.AccessDeniedMessage != nil {
		provider.AccessDeniedMessage = *update.AccessDeniedMessage
	}
	if err := model.UpdateSSOForwardProvider(provider); err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": provider})
}

func DeleteSSOForwardProvider(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorMsg(c, "invalid provider id")
		return
	}
	if err := model.DeleteSSOForwardProvider(id); err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func UnbindSSOForwardOAuthByAdmin(c *gin.Context) {
	userID, errUser := strconv.Atoi(c.Param("user_id"))
	providerID, errProvider := strconv.Atoi(c.Param("provider_id"))
	if errUser != nil || errProvider != nil || userID <= 0 || providerID <= 0 {
		common.ApiErrorMsg(c, "invalid id")
		return
	}
	targetUser, err := model.GetUserById(userID, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if !canManageTargetRole(c.GetInt("role"), targetUser.Role) {
		common.ApiErrorMsg(c, "no permission")
		return
	}
	authorization := requireAdminUserProof(c, service.VerificationScopeAdminUserBindingClear, service.AdminUserBindingContext{
		UserID: userID, ProviderID: providerID, ProviderType: model.ProviderTypeSSOForward,
	})
	if authorization == nil {
		return
	}
	if err := model.DeleteSSOForwardOAuthBinding(userID, providerID); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, userID, "user.binding_clear", map[string]any{
		"bindingType": model.ProviderTypeSSOForward, "provider_id": providerID,
		"username": targetUser.Username, "verification_method": authorization.Method,
	})
	c.JSON(http.StatusOK, gin.H{"success": true})
}

func HandleSSOForwardLogin(c *gin.Context) {
	provider, err := model.GetSSOForwardProviderBySlug(c.Param("slug"))
	if err != nil || !provider.Enabled {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "provider unavailable"})
		return
	}
	state, _, err := model.CreateAuthFlow(model.AuthFlowCreate{
		Purpose: "sso_forward", Provider: provider.Slug, Intent: model.AuthFlowIntentLogin,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	})
	if err != nil {
		common.ApiErrorMsg(c, "cannot start login")
		return
	}
	target, err := url.Parse(provider.SsoForwardUrl)
	if err != nil {
		common.ApiErrorMsg(c, "invalid provider URL")
		return
	}
	q := target.Query()
	q.Set("server", provider.TargetServer)
	q.Set("state", state)
	target.RawQuery = q.Encode()
	ssoForwardCookie(c, state, 600)
	c.Header("Cache-Control", "no-store")
	c.Redirect(http.StatusFound, target.String())
}

func getSSOForwardUserInfo(ctx context.Context, provider *model.SSOForwardProvider, token string) (string, error) {
	target, err := url.Parse(provider.CheckTokenUrl)
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return "", errors.New("invalid checkToken URL")
	}
	q := target.Query()
	q.Set("access_token", token)
	target.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return "", errors.New("invalid checkToken request")
	}
	req.Header.Set("Accept", "application/json")
	client := http.Client{Timeout: 10 * time.Second}
	if shared := service.GetHttpClient(); shared != nil {
		client = *shared
		client.Timeout = 10 * time.Second
	}
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return "", errors.New("checkToken request failed")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", errors.New("checkToken rejected token")
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, ssoForwardMaxResponseBytes+1))
	if err != nil || len(body) > ssoForwardMaxResponseBytes || !gjson.ValidBytes(body) {
		return "", errors.New("invalid checkToken response")
	}
	return string(body), nil
}

func HandleSSOForwardCallback(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	provider, err := model.GetSSOForwardProviderBySlug(c.Param("slug"))
	if err != nil || !provider.Enabled {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "provider unavailable"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var callback struct {
		State       string `json:"state"`
		AccessToken string `json:"access_token"`
	}
	if err := common.DecodeJson(c.Request.Body, &callback); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid callback"})
		return
	}
	state := callback.State
	cookie, cookieErr := c.Request.Cookie(ssoForwardFlowCookie)
	if cookieErr != nil || state == "" || len(state) > 256 || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(state)) != 1 {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "invalid login state"})
		return
	}
	match := model.AuthFlowMatch{Purpose: "sso_forward", Provider: provider.Slug, Intent: model.AuthFlowIntentLogin}
	if _, err := model.GetAuthFlow(state, match); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "invalid login state"})
		return
	}
	ssoForwardCookie(c, "", -1)
	accessToken := callback.AccessToken
	if accessToken == "" || len(accessToken) > ssoForwardMaxTokenLength {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid access token"})
		return
	}
	if _, err := model.ConsumeAuthFlow(state, match); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "invalid login state"})
		return
	}
	body, err := getSSOForwardUserInfo(c.Request.Context(), provider, accessToken)
	if err != nil {
		common.ApiErrorMsg(c, "provider verification failed")
		return
	}
	allowed, deniedMessage, err := oauth.EvaluateProviderAccessPolicy(provider.AccessPolicy, provider.AccessDeniedMessage, provider.Name, body)
	if err != nil {
		common.ApiErrorMsg(c, "invalid access policy")
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": deniedMessage})
		return
	}
	subject := gjson.Get(body, provider.UserIdField).String()
	if subject == "" || len(subject) > 256 {
		common.ApiErrorMsg(c, "invalid provider identity")
		return
	}
	user, err := model.GetUserByOAuthBindingWithType(model.ProviderTypeSSOForward, provider.Id, subject)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		common.ApiErrorMsg(c, "login failed")
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if !common.RegisterEnabled {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "registration disabled"})
			return
		}
		username := gjson.Get(body, provider.UsernameField).String()
		if username == "" || len(username) > model.UserNameMaxLength {
			username = fmt.Sprintf("sso%d_%s", provider.Id, common.GetRandomString(8))
		}
		if taken, checkErr := model.CheckUserExistOrDeleted(username, ""); checkErr != nil {
			common.ApiErrorMsg(c, "login failed")
			return
		} else if taken {
			username = fmt.Sprintf("sso%d_%s", provider.Id, common.GetRandomString(8))
		}
		display := gjson.Get(body, provider.DisplayNameField).String()
		if display == "" {
			display = username
		}
		email := model.NormalizeEmail(gjson.Get(body, provider.EmailField).String())
		if email != "" {
			if err := model.EnsureEmailAvailable(email, 0); err != nil {
				common.ApiErrorMsg(c, "email unavailable")
				return
			}
		}
		user = &model.User{Username: username, DisplayName: display, Email: email, Role: common.RoleCommonUser, Status: common.UserStatusEnabled}
		err = model.DB.Transaction(func(tx *gorm.DB) error {
			if err := user.InsertWithTx(tx, 0); err != nil {
				return err
			}
			return model.CreateUserOAuthBindingWithTx(tx, &model.UserOAuthBinding{UserId: user.Id, ProviderType: model.ProviderTypeSSOForward, ProviderId: provider.Id, ProviderUserId: subject})
		})
		if err != nil {
			common.ApiErrorMsg(c, "login failed")
			return
		}
		user.FinalizeOAuthUserCreation(0)
	}
	if user.Status != common.UserStatusEnabled {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "user disabled"})
		return
	}
	c.Set("login_method", "sso_forward")
	setupLogin(user, nil, c)
}
