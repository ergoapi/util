// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package exgin

import (
	"math"
	"strconv"

	errors "github.com/ergoapi/util/exerror"

	"github.com/gin-gonic/gin"
)

// GinsQueryStr query string
func GinsQueryStr(c *gin.Context, key string, defaultval ...string) string {
	val := c.Query(key)
	if val != "" {
		return val
	}
	if len(defaultval) == 0 {
		errors.Bomb("query param[%s] is necessary", key)
	}
	return defaultval[0]
}

// Deprecated: 请使用 c.Query(key)。
func GinsQueryStrNull(c *gin.Context, key string) string {
	return c.Query(key)
}

// GinsQueryInt query int
func GinsQueryInt(c *gin.Context, key string, defaultVal ...int) int {
	raw := c.Query(key)
	if raw == "" {
		if len(defaultVal) == 0 {
			errors.Bomb("query param[%s] is necessary", key)
		}
		return defaultVal[0]
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		errors.Bomb("cannot convert [%s] to int", raw)
	}
	return value
}

// GinsQueryInt64 query int64
func GinsQueryInt64(c *gin.Context, key string, defaultVal ...int64) int64 {
	raw := c.Query(key)
	if raw == "" {
		if len(defaultVal) == 0 {
			errors.Bomb("query param[%s] is necessary", key)
		}
		return defaultVal[0]
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		errors.Bomb("cannot convert [%s] to int64", raw)
	}
	return value
}

// GinsQueryBool query bool
func GinsQueryBool(c *gin.Context, key string, defaultVal ...bool) bool {
	strv := c.Query(key)
	if strv != "" {
		boolv, err := strconv.ParseBool(strv)
		if err != nil {
			return false
		}
		return boolv
	}

	if len(defaultVal) == 0 {
		return false
	}

	return defaultVal[0]
}

// GinsParamStr param str
func GinsParamStr(c *gin.Context, field string) string {
	val := c.Param(field)
	if val == "" {
		errors.Bomb("url param[%s] is null", field)
	}
	return val
}

// GinsParamInt64 param str
func GinsParamInt64(c *gin.Context, field string) int64 {
	strval := GinsParamStr(c, field)
	intval, err := strconv.ParseInt(strval, 10, 64)
	if err != nil {
		errors.Bomb("cannot convert %s to int64", strval)
	}
	return intval
}

// GinsParamInt param str
func GinsParamInt(c *gin.Context, field string) int {
	return int(GinsParamInt64(c, field))
}

// GinsOffset offset
func GinsOffset(c *gin.Context, limit int) int {
	if limit <= 0 {
		limit = 10
	}
	page := max(GinsQueryInt(c, "page", 1), 1)
	if page-1 > math.MaxInt/limit {
		errors.Bomb("page offset is too large")
	}
	return (page - 1) * limit
}

// Deprecated: 请使用 c.GetHeader(headerkey)。
func GinsHeader(c *gin.Context, headerkey string) string {
	return c.GetHeader(headerkey)
}
