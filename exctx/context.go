// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exctx

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"

	"github.com/cockroachdb/errors"

	"github.com/ergoapi/util/exnet"

	"github.com/gin-gonic/gin"
)

const traceKey = contextKey("trace")

// IP 只作为进程标识的一部分，避免在每次请求和日志调用时遍历网卡。
var traceIP = sync.OnceValue(func() uint32 {
	ip, err := exnet.LocalIP()
	if err != nil || ip.To4() == nil {
		return 0
	}
	return binary.BigEndian.Uint32(ip.To4())
})

type contextKey string

func (c contextKey) String() string {
	return string(c)
}

type Trace struct {
	TraceID     string
	SpanID      string
	Caller      string
	SrcMethod   string
	HintCode    int64
	HintContent string
}

type TraceContext struct {
	Trace
	CSpanID string
}

func NewTrace() *TraceContext {
	trace := &TraceContext{}
	trace.TraceID = GetTraceID()
	trace.SpanID = NewSpanID()
	return trace
}

func NewSpanID() string {
	timestamp := uint32(time.Now().Unix())
	return fmt.Sprintf("%08x%08x", traceIP()^timestamp, rand.Uint32())
}

func GetTraceID() string {
	now := time.Now()
	return fmt.Sprintf("%08x%08x%04x%04x%06xb0", traceIP(), uint32(now.Unix()),
		now.UnixNano()&0xffff, os.Getpid()&0xffff, rand.Int31n(1<<24))
}

func GetTraceContext(ctx context.Context) *TraceContext {
	if ginCtx, ok := ctx.(*gin.Context); ok {
		value, _ := ginCtx.Get(traceKey.String())
		if trace, ok := value.(*TraceContext); ok && trace != nil {
			return trace
		}
		if ginCtx.Request == nil {
			return NewTrace()
		}
		ctx = ginCtx.Request.Context()
	}

	traceContext, ok := ctx.Value(traceKey).(*TraceContext)
	if ok && traceContext != nil {
		return traceContext
	}
	return NewTrace()
}

func SetGinTraceContext(c *gin.Context, trace *TraceContext) error {
	if trace == nil || c == nil {
		return errors.New("exctx is nil")
	}
	c.Set(traceKey.String(), trace)
	return nil
}

func SetTraceContext(ctx context.Context, trace *TraceContext) context.Context {
	if trace == nil {
		return ctx
	}
	return context.WithValue(ctx, traceKey, trace)
}
