// AGPL License
// Copyright (c) 2021 ysicing <i@ysicing.me>

package environ

import "strings"

// Proxy return proxy var
func Proxy() map[string]string {
	environ := map[string]string{}
	for _, key := range []string{"no_proxy", "http_proxy", "https_proxy"} {
		upper := strings.ToUpper(key)
		value := getenv(upper)
		if value == "" {
			value = getenv(key)
		}
		if value != "" {
			environ[key] = value
			environ[upper] = value
		}
	}
	return environ
}
