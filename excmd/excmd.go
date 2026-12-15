//  Copyright (c) 2021. The EFF Team Authors.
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

package excmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// RunCmd is exec on os ,no return
func RunCmd(name string, arg ...string) error {
	cmd := exec.Command(name, arg[:]...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	return cmd.Run()
}

// RunCmdRes is exec on os , return result
func RunCmdRes(name string, arg ...string) (string, error) {
	cmd := exec.Command(name, arg[:]...)
	cmd.Stdin = os.Stdin
	var b bytes.Buffer
	cmd.Stdout = &b
	cmd.Stderr = &b
	err := cmd.Run()
	if err != nil {
		return "", err
	}
	return b.String(), nil
}

// DownloadFile 保留原有调用方式，需要处理失败时请使用 DownloadFileWithError。
func DownloadFile(url string, location string) {
	_ = DownloadFileWithError(url, location)
}

// DownloadFileWithError 下载到指定文件或已有目录，完整写入后再替换目标文件。
func DownloadFileWithError(url, location string) error {
	client := http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", resp.Status)
	}

	if info, err := os.Stat(location); err == nil && info.IsDir() {
		urlPath := resp.Request.URL.Path
		name := path.Base(urlPath)
		if urlPath == "" || strings.HasSuffix(urlPath, "/") {
			name = "index.html"
		}
		if name == "." || !filepath.IsLocal(name) || filepath.Base(name) != name {
			return fmt.Errorf("invalid download filename %q", name)
		}
		location = filepath.Join(location, name)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}

	temp, err := os.CreateTemp(filepath.Dir(location), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, err = io.Copy(temp, resp.Body)
	if err = errors.Join(err, temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), location)
}

// CheckBin 检查二进制是否存在
func CheckBin(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}
