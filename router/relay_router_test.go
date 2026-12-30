package router

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModelCapabilitiesUseOrdinaryAPIKeyAuthentication(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, i18n.Init())
	originalMemory := common.MemoryCacheEnabled
	originalPrices := ratio_setting.ModelPrice2JSONString()
	common.MemoryCacheEnabled = false
	t.Cleanup(func() {
		common.MemoryCacheEnabled = originalMemory
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(originalPrices))
		model.InvalidatePricingCache()
	})
	require.NoError(t, model.DB.AutoMigrate(&model.Model{}, &model.Channel{}, &model.Vendor{}, &model.Option{}))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{"public-model":1,"other-model":1,"private-model":1}`))
	contextLength, outputLimit := int64(1048576), int64(8192)
	require.NoError(t, model.DB.Create(&model.Model{
		ModelName: "public-model", ContextLength: &contextLength, MaxOutputTokens: &outputLimit,
		Description: "Management-only description", Status: 1, SyncOfficial: 1,
	}).Error)
	channel := model.Channel{Type: 1, Status: 1, Name: "management-only-channel", Key: "fixture-only", Models: "public-model,other-model,private-model", Group: "default"}
	require.NoError(t, model.DB.Create(&channel).Error)
	for _, name := range []string{"public-model", "other-model"} {
		require.NoError(t, model.DB.Create(&model.Ability{ChannelId: channel.Id, Model: name, Group: "default", Enabled: true}).Error)
	}
	require.NoError(t, model.DB.Create(&model.Ability{ChannelId: channel.Id, Model: "private-model", Group: "other-team", Enabled: true}).Error)
	model.RefreshPricing()

	user := model.User{
		Username: "models-user",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
		Quota:    100,
	}
	require.NoError(t, model.DB.Create(&user).Error)
	require.NoError(t, model.DB.Create(&model.Token{
		UserId:             user.Id,
		Key:                "modelstestkey",
		Status:             common.TokenStatusEnabled,
		ExpiredTime:        -1,
		UnlimitedQuota:     true,
		ModelLimitsEnabled: true,
		ModelLimits:        "public-model",
		DeviceID:           "Workstation-01",
	}).Error)

	engine := gin.New()
	SetApiRouter(engine)
	SetRelayRouter(engine)
	SetDashboardRouter(engine)
	SetTaskRouter(engine)
	SetVideoRouter(engine)
	SetTaskPluginProtocolRouter(engine)
	require.NoError(t, model.DB.AutoMigrate(&model.Task{}))

	tests := []struct {
		name           string
		path           string
		headerName     string
		expectedObject string
		expectedField  string
	}{
		{
			name:           "OpenAI bearer token",
			path:           "/v1/models",
			headerName:     "Authorization",
			expectedObject: "list",
			expectedField:  "data",
		},
		{
			name:          "Anthropic API key header",
			path:          "/v1/models",
			headerName:    "x-api-key",
			expectedField: "data",
		},
		{
			name:          "Gemini API key header",
			path:          "/v1/models",
			headerName:    "x-goog-api-key",
			expectedField: "models",
		},
		{
			name:          "Gemini API key query",
			path:          "/v1/models?key=modelstestkey",
			expectedField: "models",
		},
		{
			name:          "Gemini native model list",
			path:          "/v1beta/models",
			headerName:    "x-goog-api-key",
			expectedField: "models",
		},
		{
			name:           "Gemini OpenAI compatible model list",
			path:           "/v1beta/openai/models",
			headerName:     "Authorization",
			expectedObject: "list",
			expectedField:  "data",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			if test.headerName != "" {
				value := "modelstestkey"
				if test.headerName == "Authorization" {
					value = "Bearer " + value
				}
				request.Header.Set(test.headerName, value)
				if test.headerName == "x-api-key" {
					request.Header.Set("anthropic-version", "2023-06-01")
				}
			}

			engine.ServeHTTP(recorder, request)

			require.Equal(t, http.StatusOK, recorder.Code)
			var payload map[string]any
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &payload))
			assert.Contains(t, payload, test.expectedField)
			assert.NotContains(t, payload, "error")
			rows, ok := payload[test.expectedField].([]any)
			require.True(t, ok)
			require.Len(t, rows, 1, "API key model and group restrictions must remain active")
			entry, ok := rows[0].(map[string]any)
			require.True(t, ok)
			assert.EqualValues(t, contextLength, entry["context_length"])
			assert.EqualValues(t, outputLimit, entry["max_output_tokens"])
			for _, field := range []string{"bound_channels", "enable_groups", "sync_official"} {
				assert.NotContains(t, entry, field)
			}
			assert.NotContains(t, recorder.Body.String(), "Management-only description")
			assert.NotContains(t, recorder.Body.String(), "management-only-channel")
			if test.expectedObject != "" {
				assert.Equal(t, test.expectedObject, payload["object"])
			}
		})
	}
	t.Run("ordinary key reads model detail", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "/v1/models/public-model", nil)
		request.Header.Set("Authorization", "Bearer modelstestkey")
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)
		var entry map[string]any
		require.NoError(t, common.Unmarshal(response.Body.Bytes(), &entry))
		assert.Equal(t, "public-model", entry["id"])
		assert.EqualValues(t, contextLength, entry["context_length"])
		assert.EqualValues(t, outputLimit, entry["max_output_tokens"])
	})
	for _, name := range []string{"other-model", "private-model"} {
		t.Run("deny unauthorized model "+name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/v1/models/"+name, nil)
			request.Header.Set("Authorization", "Bearer modelstestkey")
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			assert.Equal(t, http.StatusNotFound, response.Code)
			assert.NotContains(t, response.Body.String(), "context_length")
		})
	}
	for _, key := range []string{"", "invalid-key"} {
		t.Run("reject missing or invalid key "+key, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/v1/models/public-model", nil)
			if key != "" {
				request.Header.Set("Authorization", "Bearer "+key)
			}
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			assert.Equal(t, http.StatusUnauthorized, response.Code)
			assert.NotContains(t, response.Body.String(), "context_length")
		})
	}
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		t.Run("ordinary key cannot use metadata management "+method, func(t *testing.T) {
			path := "/api/models/"
			if method == http.MethodGet || method == http.MethodDelete {
				path += "1"
			}
			request := httptest.NewRequest(method, path, strings.NewReader(`{"model_name":"public-model","context_length":1}`))
			request.Header.Set("Authorization", "Bearer modelstestkey")
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			assert.Equal(t, http.StatusUnauthorized, response.Code)
		})
	}

	for _, path := range []string{
		"/v1/models", "/v1/models/public-model", "/v1beta/models", "/v1beta/openai/models",
		"/dashboard/billing/subscription", "/v1/dashboard/billing/subscription",
		"/dashboard/billing/usage", "/v1/dashboard/billing/usage", "/api/usage/token/",
		"/v1/tasks/missing", "/v1/tasks/missing/artifacts", "/v1/tasks/missing/artifacts/video/content",
		"/v1/responses/missing", "/v1/videos/missing", "/v1/videos/missing/content", "/v1/video/generations/missing",
		"/mj/task/missing/fetch", "/mj/task/missing/image-seed", "/fast/mj/task/missing/fetch",
	} {
		t.Run("device independent query "+path, func(t *testing.T) {
			var expectedStatus int
			for _, devices := range [][]string{{"Workstation-01"}, nil, {"wrong-device"}, {"first", "second"}} {
				request := httptest.NewRequest(http.MethodGet, path, nil)
				request.Header.Set("Authorization", "Bearer modelstestkey")
				for _, device := range devices {
					request.Header.Add(common.DeviceIDHeader, device)
				}
				response := httptest.NewRecorder()
				engine.ServeHTTP(response, request)
				if expectedStatus == 0 {
					expectedStatus = response.Code
					require.Less(t, expectedStatus, http.StatusInternalServerError, response.Body.String())
				}
				assert.Equal(t, expectedStatus, response.Code, "device: %v; response: %s", devices, response.Body.String())
				assert.Empty(t, request.Header.Values(common.DeviceIDHeader))
			}
		})
	}
	for _, endpoint := range []struct{ method, path string }{
		{"POST", "/v1/chat/completions"}, {"POST", "/v1/models/public-model:generateContent"},
		{"POST", "/v1beta/models/public-model:streamGenerateContent"},
		{"POST", "/v1/responses"}, {"GET", "/v1/responses"}, {"GET", "/v1/realtime"},
		{"POST", "/v1/embeddings"}, {"POST", "/v1/images/generations"},
		{"POST", "/v1/audio/transcriptions"}, {"POST", "/v1/videos"},
		{"POST", "/v1/videos/task/remix"}, {"POST", "/v1/video/generations"},
		{"POST", "/v1/tasks/plugin"}, {"POST", "/mj/submit/imagine"},
	} {
		t.Run("inference still requires device "+endpoint.path, func(t *testing.T) {
			for _, device := range []string{"", "wrong-device"} {
				request := httptest.NewRequest(endpoint.method, endpoint.path, strings.NewReader(`{"model":"public-model"}`))
				request.Header.Set("Authorization", "Bearer modelstestkey")
				request.Header.Set("Content-Type", "application/json")
				if device != "" {
					request.Header.Set(common.DeviceIDHeader, device)
				}
				response := httptest.NewRecorder()
				engine.ServeHTTP(response, request)
				assert.Equal(t, http.StatusForbidden, response.Code, response.Body.String())
				assert.NotContains(t, response.Body.String(), "Workstation-01")
			}
		})
	}
	for _, test := range []struct {
		name   string
		values map[string]any
		status int
	}{
		{"disabled key", map[string]any{"status": common.TokenStatusDisabled}, http.StatusUnauthorized},
		{"expired key", map[string]any{"expired_time": time.Now().Add(-time.Hour).Unix()}, http.StatusUnauthorized},
		{"IP restriction", map[string]any{"allow_ips": "192.0.2.1"}, http.StatusForbidden},
	} {
		t.Run("queries retain "+test.name, func(t *testing.T) {
			require.NoError(t, model.DB.Model(&model.Token{}).Where("key = ?", "modelstestkey").Updates(test.values).Error)
			t.Cleanup(func() {
				require.NoError(t, model.DB.Model(&model.Token{}).Where("key = ?", "modelstestkey").Updates(map[string]any{
					"status": common.TokenStatusEnabled, "expired_time": -1, "allow_ips": "",
				}).Error)
			})
			for _, path := range []string{"/v1/models", "/api/usage/token/"} {
				request := httptest.NewRequest(http.MethodGet, path, nil)
				request.RemoteAddr = "203.0.113.1:1234"
				request.Header.Set("Authorization", "Bearer modelstestkey")
				response := httptest.NewRecorder()
				engine.ServeHTTP(response, request)
				if test.name == "expired key" && path == "/api/usage/token/" {
					assert.Equal(t, http.StatusOK, response.Code, "expired keys retain read-only usage access")
				} else {
					assert.Equal(t, test.status, response.Code, response.Body.String())
				}
			}
		})
	}
	t.Run("queries reject banned users", func(t *testing.T) {
		require.NoError(t, model.DB.Model(&user).Update("status", common.UserStatusDisabled).Error)
		t.Cleanup(func() {
			require.NoError(t, model.DB.Model(&user).Update("status", common.UserStatusEnabled).Error)
		})
		for _, path := range []string{"/v1/models", "/api/usage/token/"} {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set("Authorization", "Bearer modelstestkey")
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			assert.Equal(t, http.StatusForbidden, response.Code, response.Body.String())
		}
	})
}

func setupRelayRouterTestDB(t *testing.T) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	originalIsMasterNode := common.IsMasterNode
	originalRedisEnabled := common.RedisEnabled
	originalSQLitePath := common.SQLitePath
	originalMainDatabaseType := common.MainDatabaseType()
	originalLogDatabaseType := common.LogDatabaseType()
	originalSQLDSN, hadSQLDSN := os.LookupEnv("SQL_DSN")

	common.IsMasterNode = false
	common.RedisEnabled = false
	common.SQLitePath = fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	require.NoError(t, os.Setenv("SQL_DSN", "local"))
	require.NoError(t, model.InitDB())
	model.LOG_DB = model.DB
	require.NoError(t, model.DB.AutoMigrate(&model.User{}, &model.Token{}, &model.Ability{}))

	t.Cleanup(func() {
		if sqlDB, err := model.DB.DB(); err == nil {
			_ = sqlDB.Close()
		}
		common.IsMasterNode = originalIsMasterNode
		common.RedisEnabled = originalRedisEnabled
		common.SQLitePath = originalSQLitePath
		common.SetDatabaseTypes(originalMainDatabaseType, originalLogDatabaseType)
		if hadSQLDSN {
			require.NoError(t, os.Setenv("SQL_DSN", originalSQLDSN))
		} else {
			require.NoError(t, os.Unsetenv("SQL_DSN"))
		}
	})
}
