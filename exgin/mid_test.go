package exgin

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ergoapi/util/exctx"
	"github.com/ergoapi/util/exerror"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestQueryIntegers(t *testing.T) {
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/?page=-2&id=9223372036854775807&overflow=9223372036854775808&empty=", nil)
	require.Equal(t, -2, GinsQueryInt(ctx, "page", 1))
	require.Equal(t, int64(math.MaxInt64), GinsQueryInt64(ctx, "id"))
	require.Equal(t, 1, GinsQueryInt(ctx, "empty", 1))
	require.Equal(t, int64(9), GinsQueryInt64(ctx, "missing", 9))
	require.PanicsWithValue(t, exerror.ErgoError{Message: "query param[missing] is necessary"}, func() {
		GinsQueryInt(ctx, "missing")
	})
	require.PanicsWithValue(t, exerror.ErgoError{Message: "cannot convert [9223372036854775808] to int"}, func() {
		GinsQueryInt(ctx, "overflow", 1)
	})
	require.PanicsWithValue(t, exerror.ErgoError{Message: "cannot convert [9223372036854775808] to int64"}, func() {
		GinsQueryInt64(ctx, "overflow")
	})
}

func TestRequestTraceAndOffset(t *testing.T) {
	engine := gin.New()
	engine.Use(exTraceID())
	engine.GET("/", func(ctx *gin.Context) {
		trace := exctx.GetTraceContext(ctx)
		if trace != exctx.GetTraceContext(ctx.Request.Context()) || trace.TraceID != "request-id" || trace.SpanID == "" {
			t.Errorf("inconsistent trace %+v", trace)
		}
		if GinsOffset(ctx, 10) != 0 {
			t.Error("invalid page must not yield a negative offset")
		}
	})
	req := httptest.NewRequest(http.MethodGet, "/?page=0", nil)
	req.Header.Set("X-Trace-Id", "request-id")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, req)
	if response.Header().Get("X-Trace-Id") != "request-id" {
		t.Fatal("missing trace header")
	}
}
