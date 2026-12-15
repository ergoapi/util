// Copyright (c) 2025-2025 All rights reserved.
//
// The original source code is licensed under the DO WHAT THE FUCK YOU WANT TO PUBLIC LICENSE.
//
// You may review the terms of licenses in the LICENSE file.

package file

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type countedWriter struct {
	io.Writer
	closes int
}

func (writer *countedWriter) Close() error {
	writer.closes++
	return nil
}

func TestCloseSharedWriter(t *testing.T) {
	writer := &countedWriter{Writer: io.Discard}
	hook := &LevelSplitHook{writers: map[logrus.Level]io.Writer{
		logrus.ErrorLevel: writer,
		logrus.FatalLevel: writer,
		logrus.PanicLevel: writer,
	}}
	require.NoError(t, hook.Close())
	require.NoError(t, hook.Close())
	require.Equal(t, 1, writer.closes)
}

func TestNewLevelSplitHook(t *testing.T) {
	tempDir := t.TempDir()

	t.Run("必需参数验证", func(t *testing.T) {
		_, err := NewLevelSplitHook(LevelSplitConfig{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "log directory is required")
	})

	t.Run("默认配置", func(t *testing.T) {
		hook, err := NewLevelSplitHook(LevelSplitConfig{
			LogDir: tempDir,
		})
		require.NoError(t, err)

		splitHook := hook.(*LevelSplitHook)
		assert.Equal(t, ".log", splitHook.config.FileSuffix)
		assert.NotNil(t, splitHook.config.Formatter)
		assert.Equal(t, 4, len(splitHook.config.Levels)) // 默认4个常用级别
		assert.Equal(t, 100, splitHook.config.MaxSize)
		assert.Equal(t, 5, splitHook.config.MaxBackups)
		assert.Equal(t, 30, splitHook.config.MaxAge)
	})

	t.Run("文件前缀和后缀", func(t *testing.T) {
		hook, err := NewLevelSplitHook(LevelSplitConfig{
			LogDir:     tempDir,
			FilePrefix: "app",
			FileSuffix: ".txt",
		})
		require.NoError(t, err)

		log := logrus.New()
		log.SetLevel(logrus.DebugLevel)
		log.SetOutput(io.Discard)
		log.AddHook(hook)

		log.Info("test message")

		// 验证文件创建
		expectedFile := filepath.Join(tempDir, "app_info.txt")
		_, err = os.Stat(expectedFile)
		assert.NoError(t, err)
	})

	t.Run("选择性级别", func(t *testing.T) {
		hook, err := NewLevelSplitHook(LevelSplitConfig{
			LogDir: tempDir,
			Levels: []logrus.Level{
				logrus.ErrorLevel,
				logrus.InfoLevel,
			},
		})
		require.NoError(t, err)

		splitHook := hook.(*LevelSplitHook)
		assert.Equal(t, 2, len(splitHook.writers))
		assert.Contains(t, splitHook.writers, logrus.InfoLevel)
		assert.Contains(t, splitHook.writers, logrus.ErrorLevel)
		assert.NotContains(t, splitHook.writers, logrus.DebugLevel)
	})

	t.Run("级别独立配置", func(t *testing.T) {
		hook, err := NewLevelSplitHook(LevelSplitConfig{
			LogDir: tempDir,
			Levels: []logrus.Level{
				logrus.ErrorLevel,
				logrus.InfoLevel,
			},
			MaxSize: 50, // 全局默认
			LevelConfig: map[logrus.Level]LevelFileConfig{
				logrus.ErrorLevel: {
					MaxSize:  200, // Error 级别覆盖
					Compress: true,
				},
			},
		})
		require.NoError(t, err)
		assert.NotNil(t, hook)
	})
}

func TestLevelSplitHook_Fire(t *testing.T) {
	tempDir := t.TempDir()

	hook, err := NewLevelSplitHook(LevelSplitConfig{
		LogDir: tempDir,
		Levels: []logrus.Level{
			logrus.ErrorLevel,
			logrus.WarnLevel,
			logrus.InfoLevel,
			logrus.DebugLevel,
		},
	})
	require.NoError(t, err)

	log := logrus.New()
	log.SetLevel(logrus.DebugLevel)
	log.AddHook(hook)
	log.SetOutput(io.Discard)

	// 记录各级别日志
	log.Debug("debug message")
	log.Info("info message")
	log.Warn("warn message")
	log.Error("error message")

	// 验证文件创建和内容
	testCases := []struct {
		level   string
		message string
	}{
		{"debug", "debug message"},
		{"info", "info message"},
		{"warn", "warn message"},
		{"error", "error message"},
	}

	for _, tc := range testCases {
		t.Run(tc.level, func(t *testing.T) {
			filename := filepath.Join(tempDir, tc.level+".log")
			content, err := os.ReadFile(filename)
			require.NoError(t, err)
			assert.Contains(t, string(content), tc.message)

			// 确保只包含该级别的日志
			for _, other := range testCases {
				if other.level != tc.level {
					assert.NotContains(t, string(content), other.message)
				}
			}
		})
	}
}

func TestLevelSplitHook_MixedFormat(t *testing.T) {
	tempDir := t.TempDir()

	textFormatter := &logrus.TextFormatter{
		DisableTimestamp: true,
	}

	jsonFormatter := &logrus.JSONFormatter{
		DisableTimestamp: true,
	}

	hook, err := NewLevelSplitHook(LevelSplitConfig{
		LogDir: tempDir,
		Levels: []logrus.Level{
			logrus.InfoLevel,
			logrus.ErrorLevel,
		},
		Formatter: jsonFormatter, // 默认 JSON
		LevelConfig: map[logrus.Level]LevelFileConfig{
			logrus.InfoLevel: {
				Formatter: textFormatter, // Info 用 Text
			},
		},
	})
	require.NoError(t, err)

	log := logrus.New()
	log.SetLevel(logrus.InfoLevel)
	log.AddHook(hook)
	log.SetOutput(io.Discard)

	log.Info("info message")
	log.Error("error message")

	// 检查 Info 文件是 Text 格式
	infoContent, err := os.ReadFile(filepath.Join(tempDir, "info.log"))
	require.NoError(t, err)
	assert.Contains(t, string(infoContent), "level=info")
	assert.NotContains(t, string(infoContent), "{")

	// 检查 Error 文件是 JSON 格式
	errorContent, err := os.ReadFile(filepath.Join(tempDir, "error.log"))
	require.NoError(t, err)
	assert.Contains(t, string(errorContent), "{")
	assert.Contains(t, string(errorContent), `"level":"error"`)
}

// 确保 Error/Fatal/Panic 级别共用同一个 writer（即顺序无关）
func TestLevelSplitHook_ErrorWriterReuse_OrderIndependence(t *testing.T) {
	tempDir := t.TempDir()

	// 将 Fatal、Panic 放在 Error 之前，验证不会重复创建 error 日志 writer
	hook, err := NewLevelSplitHook(LevelSplitConfig{
		LogDir: tempDir,
		Levels: []logrus.Level{
			logrus.FatalLevel,
			logrus.PanicLevel,
			logrus.ErrorLevel,
		},
	})
	require.NoError(t, err)

	split := hook.(*LevelSplitHook)

	wErr, okErr := split.writers[logrus.ErrorLevel]
	wFatal, okFatal := split.writers[logrus.FatalLevel]
	wPanic, okPanic := split.writers[logrus.PanicLevel]

	require.True(t, okErr)
	require.True(t, okFatal)
	require.True(t, okPanic)
	require.NotNil(t, wErr)
	require.NotNil(t, wFatal)
	require.NotNil(t, wPanic)

	// 指针相等，确保只有一个底层 writer
	assert.True(t, wErr == wFatal && wErr == wPanic)
}

// TestLevelSplitHook_ErrorLevelMerging 测试 Error 及以上级别都写入同一个 error.log
func TestLevelSplitHook_ErrorLevelMerging(t *testing.T) {
	tempDir := t.TempDir()

	// 创建 Hook，包含 Error、Fatal、Panic 级别
	hook, err := NewLevelSplitHook(LevelSplitConfig{
		LogDir: tempDir,
		Levels: []logrus.Level{
			logrus.PanicLevel,
			logrus.FatalLevel,
			logrus.ErrorLevel,
			logrus.WarnLevel,
			logrus.InfoLevel,
		},
		Formatter: &logrus.TextFormatter{
			DisableTimestamp: true,
		},
	})
	require.NoError(t, err)

	// 创建测试 logger
	logger := logrus.New()
	logger.SetLevel(logrus.TraceLevel)
	logger.AddHook(hook)
	logger.SetOutput(io.Discard)

	// 写入不同级别的日志
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")

	// 手动创建 Fatal 和 Panic 的 Entry 并触发 Hook（避免程序退出）
	fatalEntry := logrus.NewEntry(logger).WithField("level", "fatal")
	fatalEntry.Level = logrus.FatalLevel
	fatalEntry.Message = "fatal message"
	_ = hook.Fire(fatalEntry)

	panicEntry := logrus.NewEntry(logger).WithField("level", "panic")
	panicEntry.Level = logrus.PanicLevel
	panicEntry.Message = "panic message"
	_ = hook.Fire(panicEntry)

	// 关闭 Hook 确保文件写入
	if closer, ok := hook.(interface{ Close() error }); ok {
		_ = closer.Close()
	}

	// 验证 error.log 包含所有错误级别
	t.Run("error.log contains all error levels", func(t *testing.T) {
		errorLogPath := filepath.Join(tempDir, "error.log")
		assert.FileExists(t, errorLogPath)

		content, err := os.ReadFile(errorLogPath)
		require.NoError(t, err)

		// Error、Fatal、Panic 的日志都应该在 error.log 中
		assert.Contains(t, string(content), "error message")
		assert.Contains(t, string(content), "fatal message")
		assert.Contains(t, string(content), "panic message")
	})

	// 验证没有创建单独的 fatal.log 和 panic.log
	t.Run("no separate fatal or panic log files", func(t *testing.T) {
		fatalLogPath := filepath.Join(tempDir, "fatal.log")
		panicLogPath := filepath.Join(tempDir, "panic.log")

		assert.NoFileExists(t, fatalLogPath)
		assert.NoFileExists(t, panicLogPath)
	})

	// 验证其他级别的日志文件正常
	t.Run("other level logs work correctly", func(t *testing.T) {
		// warn.log 只包含 warn
		warnLogPath := filepath.Join(tempDir, "warn.log")
		assert.FileExists(t, warnLogPath)
		content, _ := os.ReadFile(warnLogPath)
		assert.Contains(t, string(content), "warn message")
		assert.NotContains(t, string(content), "error message")

		// info.log 只包含 info
		infoLogPath := filepath.Join(tempDir, "info.log")
		assert.FileExists(t, infoLogPath)
		content, _ = os.ReadFile(infoLogPath)
		assert.Contains(t, string(content), "info message")
		assert.NotContains(t, string(content), "warn message")
	})
}
