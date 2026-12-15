// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

// Package exsink 定义旧版通知接口。
//
// Deprecated: 请直接使用具体的通知客户端，如 exsink/bark。子包不受影响。
package exsink

// Deprecated: 请直接创建具体的通知客户端。
type SinkFactory struct{}

// Deprecated: 请使用具体客户端的发送方法，按需在调用方定义接口。
type EventSink interface {
	SendEvent(any) error
}

// Deprecated: 请直接创建具体的通知客户端，例如 bark.NewBark。
func NewSinkFactory() *SinkFactory {
	return &SinkFactory{}
}
