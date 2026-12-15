// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

// Package bark provides Bark notification support.
package bark

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Level string

const (
	DefaultLevel       Level = "active"        // 默认, 系统立即亮屏
	TimeSensitiveLevel Level = "timeSensitive" // 时效性, 可在专注模式下显示通知
	PassiveLevel       Level = "passive"       // 系统不亮屏, 仅放到通知列表
)

type Bark struct {
	client    *http.Client
	APIUrl    string `json:"-"`          // bark url
	Title     string `json:"title"`      // 标题
	Body      string `json:"body"`       // 内容
	DeviceKey string `json:"device_key"` // 设备key

	// optional args
	Level             Level  `json:"level,omitempty"`             // 级别
	AutomaticallyCopy string `json:"automaticallyCopy,omitempty"` // 是否自动复制, 设置值只能为1
	Copy              string `json:"copy,omitempty"`              // 复制内容
	Sound             string `json:"sound,omitempty"`             // 铃声
	Icon              string `json:"icon,omitempty"`              // 图标
	Group             string `json:"group,omitempty"`             // 分组
	IsArchive         string `json:"isArchive,omitempty"`         // 是否存档，设置值只能为1
	URL               string `json:"url,omitempty"`               // 点击跳转的url
}

type Core struct {
	Title string `json:"title"`           // 标题
	Body  string `json:"body"`            // 内容
	URL   string `json:"url,omitempty"`   // 点击跳转的url
	Copy  string `json:"copy,omitempty"`  // 复制内容
	Group string `json:"group,omitempty"` // 分组
}

type Result struct {
	Code      int64  `json:"code,omitempty"`
	Message   string `json:"message,omitempty"`
	Timestamp int64  `json:"timestamp,omitempty"`
}

func (b *Bark) api() string {
	if strings.HasSuffix(b.APIUrl, "/") {
		return fmt.Sprintf("%spush", b.APIUrl)
	}
	return fmt.Sprintf("%s/push", b.APIUrl)
}

// SendEvent 只在本次请求中覆盖默认值。并发发送期间调用方应保持配置不变。
func (b *Bark) SendEvent(c Core) error {
	payload := *b
	payload.Title = cmp.Or(c.Title, b.Title)
	payload.Body = cmp.Or(c.Body, b.Body)
	payload.URL = cmp.Or(c.URL, b.URL)
	payload.Group = cmp.Or(c.Group, b.Group)
	payload.Copy = cmp.Or(c.Copy, b.Copy)
	body, err := json.Marshal(&payload)
	if err != nil {
		return err
	}
	resp, err := b.client.Post(b.api(), "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("bark send event failed, bad response status: %s", resp.Status)
	}
	return nil
}

func NewBark(url, device string, httpClient *http.Client) (*Bark, error) {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	b := &Bark{
		client:            httpClient,
		APIUrl:            url,
		Title:             "默认标题",
		Body:              "默认正文",
		DeviceKey:         device,
		Level:             DefaultLevel,
		AutomaticallyCopy: "1",
		Group:             "默认",
		IsArchive:         "1",
	}
	return b, nil
}
