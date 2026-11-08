package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAntigravityUpstreamRejectsOversizedNonstreamResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	cfg := &config.Config{Gateway: config.GatewayConfig{UpstreamResponseReadMaxBytes: 16}}
	svc := &AntigravityGatewayService{
		settingService: &SettingService{cfg: cfg},
		httpUpstream: &httpUpstreamStub{resp: &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(strings.Repeat("x", 64))),
		}},
	}
	account := &Account{Credentials: map[string]any{"base_url": "https://example.com", "api_key": "test-key"}}
	_, err := svc.ForwardUpstream(context.Background(), c, account, []byte(`{"model":"test-model","stream":false}`))
	require.ErrorIs(t, err, ErrUpstreamResponseBodyTooLarge)
	require.Equal(t, http.StatusBadGateway, recorder.Code)
	require.NotContains(t, recorder.Body.String(), strings.Repeat("x", 32))
}
