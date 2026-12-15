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

package file

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ergoapi/util/exstr"

	"github.com/cockroachdb/errors"
	recursiveCopy "github.com/otiai10/copy"
)

var (
	// FilePath filepath
	FilePath = "."
)

func init() {
	FilePath, _ = filepath.Abs(".")
}

// RealPath get an absolute path
func RealPath(path string, addSlash ...bool) (realPath string) {
	if !filepath.IsAbs(path) {
		path = FilePath + "/" + path
	}
	realPath, _ = filepath.Abs(path)
	realPath = pathAddSlash(filepath.ToSlash(realPath), addSlash...)

	return
}

// WorkDirPath program directory path
func WorkDirPath(addSlash ...bool) (path string) {
	ePath, err := os.Executable()
	if err != nil {
		ePath = FilePath
	}
	path = pathAddSlash(filepath.Dir(ePath), addSlash...)
	return
}

func pathAddSlash(path string, addSlash ...bool) string {
	if len(addSlash) > 0 && addSlash[0] && !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path
}

// Rmdir support to keep the current directory
func Rmdir(path string, notIncludeSelf ...bool) (ok bool) {
	realPath := RealPath(path)
	err := os.RemoveAll(realPath)
	ok = err == nil
	if ok && len(notIncludeSelf) > 0 && notIncludeSelf[0] {
		_ = os.Mkdir(path, os.ModePerm)
	}
	return
}

// MkFileFullPathDir file ./test/dir/xxx.txt if dir ./test/dir not exist, create it
func MkFileFullPathDir(fileName string) error {
	localDir := filepath.Dir(fileName)
	if err := Mkdir(localDir); err != nil {
		return errors.Errorf("failed to create local dir %s: %v", localDir, err)
	}
	return nil
}

func Mkdir(dirName string) error {
	return os.MkdirAll(dirName, 0755)
}

func MkDirs(dirs ...string) error {
	if len(dirs) == 0 {
		return nil
	}
	for _, dir := range dirs {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return errors.Errorf("failed to create %s, %v", dir, err)
		}
	}
	return nil
}

func MkTmpdir(dir string) (string, error) {
	return os.MkdirTemp(dir, ".dtmp-")
}

func MkTmpFile(path string) (*os.File, error) {
	return os.CreateTemp(path, ".ftmp-")
}

// Size file size
func Size(path string) float64 {
	fi, err := os.Stat(path)
	if err == nil {
		bs := float64(fi.Size())
		return bs
	}
	return 0
}

// Size2Str file size
func Size2Str(path string) string {
	fi, err := os.Stat(path)
	if err == nil {
		bs := float64(fi.Size())
		kbs := bs / 1024.0
		mbs := kbs / 1024.0
		if mbs < 1024.0 {
			return fmt.Sprintf("%v M", mbs)
		}
		gbs := mbs / 1024.0
		if gbs < 1024.0 {
			return fmt.Sprintf("%v G", gbs)
		}
		tbs := gbs / 1024.0
		return fmt.Sprintf("%v T", tbs)
	}
	return ""
}

// CheckFileExists check file exist
func CheckFileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || os.IsExist(err)
}

// WriteToFile 写文件
func WriteToFile(filePath string, data []byte) error {
	err := os.MkdirAll(filepath.Dir(filePath), 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, data, 0600)
}

// WriteFile 写文件
func WriteFile(logPath, msg string, truncate bool) error {
	fileMode := os.O_WRONLY | os.O_APPEND | os.O_CREATE
	if truncate {
		fileMode = os.O_WRONLY | os.O_TRUNC | os.O_CREATE
	}
	file, err := os.OpenFile(logPath, fileMode, 0777)
	if err != nil {
		return err
	}
	_, err = file.WriteString(msg)
	return errors.Join(err, file.Close())
}

// WriteFileWithLine 换行
func WriteFileWithLine(logPath, msg string) error {
	if err := Mkdir(filepath.Dir(logPath)); err != nil {
		return err
	}
	return WriteFile(logPath, msg+"\n", false)
}

// DirIsEmpty 验证目录是否为空
func DirIsEmpty(dir string) bool {
	infos, err := os.ReadDir(dir)
	if len(infos) == 0 || err != nil {
		return true
	}
	return false
}

// SearchFileBody 搜索文件中是否含有指定字符串
func SearchFileBody(filename, searchStr string) bool {
	body, _ := os.ReadFile(filename)
	return strings.Contains(string(body), searchStr)
}

// IsHaveFile 指定目录是否含有文件
// .开头文件除外
func IsHaveFile(path string) bool {
	files, _ := os.ReadDir(path)
	for _, file := range files {
		if !strings.HasPrefix(file.Name(), ".") {
			return true
		}
	}
	return false
}

// SearchFile 搜索指定目录是否有指定文件，指定搜索目录层数，-1为全目录搜索
func SearchFile(pathDir, name string, level int) bool {
	if level == 0 {
		return false
	}
	files, _ := os.ReadDir(pathDir)
	var dirs []fs.DirEntry
	for _, file := range files {
		if file.IsDir() {
			dirs = append(dirs, file)
			continue
		}
		if file.Name() == name {
			return true
		}
	}
	if level == 1 {
		return false
	}
	for _, dir := range dirs {
		ok := SearchFile(path.Join(pathDir, dir.Name()), name, level-1)
		if ok {
			return ok
		}
	}
	return false
}

// CheckFileExistsWithSuffix 指定目录是否含有指定后缀的文件
func CheckFileExistsWithSuffix(pathDir, suffix string) bool {
	files, _ := os.ReadDir(pathDir)
	for _, file := range files {
		if strings.HasSuffix(file.Name(), suffix) {
			return true
		}
	}
	return false
}

// RemoveFiles 删除文件
func RemoveFiles(path string) bool {
	if err := os.RemoveAll(path); err != nil {
		return false
	}
	return true
}

func ReadLines(fileName string) ([]string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var lines []string
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadString('\n')
		if err == io.EOF {
			if line != "" {
				lines = append(lines, line)
			}
			return lines, nil
		}
		if err != nil {
			return nil, err
		}
		lines = append(lines, strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
	}
}

// Deprecated: 请使用 os.ReadFile。
func ReadAll(fileName string) ([]byte, error) {
	return os.ReadFile(fileName)
}

// ReadFileOneLine 读取文件一行
func ReadFileOneLine(fileName string) string {
	file, err := os.Open(fileName)
	if err != nil {
		return ""
	}
	defer file.Close()
	buf := bufio.NewReader(file)
	line, err := buf.ReadString('\n')
	if err != nil && err != io.EOF {
		return ""
	}
	return line
}

// ReadFile reads a file with a given limit
func ReadFile(path string, limit int64) ([]byte, error) {
	if limit <= 0 {
		return os.ReadFile(path)
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return nil, err
	}

	size := st.Size()
	if limit > 0 && size > limit {
		size = limit
	}

	buf := bytes.NewBuffer(nil)
	buf.Grow(int(size))
	_, err = io.Copy(buf, io.LimitReader(f, limit))

	return buf.Bytes(), err
}

// Copy copies a file to a destination path
func Copy(sourcePath string, targetPath string, overwrite bool) error {
	if overwrite {
		return recursiveCopy.Copy(sourcePath, targetPath)
	}

	var err error

	// Convert to absolute path
	sourcePath, err = filepath.Abs(sourcePath)
	if err != nil {
		return err
	}

	// Convert to absolute path
	targetPath, err = filepath.Abs(targetPath)
	if err != nil {
		return err
	}

	return filepath.Walk(sourcePath, func(nextSourcePath string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if nextSourcePath == targetPath && fileInfo.IsDir() {
			return filepath.SkipDir
		}
		nextTargetPath := filepath.Join(targetPath, strings.TrimPrefix(nextSourcePath, sourcePath))
		if fileInfo.IsDir() {
			return Mkdir(nextTargetPath)
		}
		if !fileInfo.Mode().IsRegular() {
			return nil
		}

		_, statErr := os.Lstat(nextTargetPath)
		if os.IsNotExist(statErr) {
			return recursiveCopy.Copy(nextSourcePath, nextTargetPath)
		}
		return statErr
	})
}

// IsRecursiveSymlink checks if the provided non-resolved file info
// is a recursive symlink
func IsRecursiveSymlink(f os.FileInfo, symlinkPath string) bool {
	// check if recursive symlink
	if f.Mode()&os.ModeSymlink == os.ModeSymlink {
		resolvedPath, err := filepath.EvalSymlinks(symlinkPath)
		if err != nil || strings.HasPrefix(symlinkPath, filepath.ToSlash(resolvedPath)) {
			return true
		}
	}

	return false
}

// IsDir 是否为目录
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// DirFilesList 获取目录下的文件列表
func DirFilesList(sourcePath string, include, exclude []string) (files []string, err error) {
	// bfs遍历文件夹
	var dirs []string
	dirs = append(dirs, sourcePath)
	for len(dirs) > 0 {
		dirName := dirs[0]
		dirs = dirs[1:]

		fileInfos, err := os.ReadDir(dirName)
		if err != nil {
			return nil, err
		}

		for _, f := range fileInfos {
			fileName := dirName + "/" + f.Name()
			if f.IsDir() { // 目录
				dirs = append(dirs, fileName)
			} else if f.Type().IsRegular() { // 普通文件
				fileName = fileName[len(sourcePath)+1:]
				files = append(files, fileName)
			} else {
				// 可能是软连接等
				continue
			}
		}
	}

	if len(include) > 0 {
		var okfile []string
		for _, i := range include {
			ifiles, err := matchPattern(files, i, true)
			if err != nil {
				return nil, err
			}
			okfile = append(okfile, ifiles...)
		}
		files = exstr.DuplicateStrElement(okfile)
	}
	if len(exclude) > 0 {
		for _, e := range exclude {
			files, err = matchPattern(files, e, false)
			if err != nil {
				return nil, err
			}
		}
	}

	return files, nil
}

func matchPattern(strs []string, pattern string, include bool) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	res := make([]string, 0)
	for _, name := range strs {
		if re.MatchString(name) == include {
			res = append(res, name)
		}
	}
	return res, nil
}

// Deprecated: 请使用 os.TempDir。
func GetTempDir() string {
	return os.TempDir()
}

// CountDirFiles return count files under a directory.
func CountDirFiles(dirName string) int {
	if !IsDir(dirName) {
		return 0
	}
	var count int
	err := filepath.WalkDir(dirName, func(_ string, info fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		count++
		return nil
	})
	if err != nil {
		return 0
	}
	return count
}

// ReadDir reads the directory named by dirname and returns
func ReadDir(dirname string) ([]fs.FileInfo, error) {
	entries, err := os.ReadDir(dirname)
	if err != nil {
		return nil, err
	}
	infos := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}
