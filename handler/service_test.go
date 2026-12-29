package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestRouter(t *testing.T, s *Service) *gin.Engine {
	t.Helper()
	r := gin.New()
	BuildLeafHandler(s, r)
	return r
}

func TestGenerateInvalidServiceType(t *testing.T) {
	// 参数解析失败会在使用 leaseManager 之前返回，因此无需初始化
	r := newTestRouter(t, &Service{})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/leaf/inner/abc", nil))

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, 期望 400", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid id") {
		t.Fatalf("响应体缺少 invalid id: %s", w.Body.String())
	}
}

func TestGenerateNextId(t *testing.T) {
	r := newTestRouter(t, NewServiceTest(context.Background()))

	for _, path := range []string{
		"/api/v1/leaf/inner/2",
		"/api/v1/leaf/sharded/2",
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

		if w.Code != http.StatusOK {
			t.Fatalf("%s status=%d, 期望 200", path, w.Code)
		}
		id, err := strconv.ParseInt(w.Body.String(), 10, 64)
		if err != nil || id <= 0 {
			t.Fatalf("%s 返回非法 ID: %q", path, w.Body.String())
		}
	}
}
