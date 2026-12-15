//  Copyright (c) 2020. The EFF Team Authors.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  See the License for the specific language governing permissions and
//  limitations under the License.

package environ

import (
	"maps"
	"os"
	"strconv"
	"strings"
)

// function used to expand environment variables.
var getenv = os.Getenv

// GetEnv 获取环境变量
func GetEnv(envstr string, fallback ...string) string {
	e := getenv(envstr)
	if e == "" && len(fallback) > 0 {
		e = fallback[0]
	}
	return e
}

// GetEnvAsInt 获取环境变量
func GetEnvAsInt(envstr string, fallback int) int {
	if v := os.Getenv(envstr); v != "" {
		value, err := strconv.Atoi(v)
		if err != nil {
			return fallback
		}
		return value
	}
	return fallback
}

// GetEnvAsFloat64 获取环境变量
func GetEnvAsFloat64(envstr string, fallback float64) float64 {
	if v := os.Getenv(envstr); v != "" {
		value, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return fallback
		}
		return value
	}
	return fallback
}

// Environ 类似 os.Environ, 返回key-value map[string]string.
func Environ() map[string]string {
	envList := os.Environ()
	envMap := make(map[string]string, len(envList))

	for _, str := range envList {
		key, value, _ := strings.Cut(str, "=")
		envMap[key] = value
	}
	return envMap
}

// Expand is a helper function to expand the PATH parameter in
// the pipeline environment.
func Expand(env map[string]string) map[string]string {
	expanded := make(map[string]string, len(env))
	maps.Copy(expanded, env)
	if path := expanded["PATH"]; path != "" {
		expanded["PATH"] = os.Expand(path, getenv)
	}
	return expanded
}

// Deprecated: 请使用 os.Setenv。
func Setenv(varname, data string) error {
	return os.Setenv(varname, data)
}

// Deprecated: 请使用 os.Unsetenv。
func Unsetenv(varname string) error {
	return os.Unsetenv(varname)
}
