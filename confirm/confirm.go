// AGPL License
// Copyright (c) 2021 ysicing <i@ysicing.me>

// Package confirm 提供命令行确认提示。
//
// Deprecated: 请改用 Huh（charm.land/huh/v2）。项目地址 https://github.com/charmbracelet/huh
package confirm

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/cockroachdb/errors"
	"github.com/manifoldco/promptui"
)

// Confirm 显示提示并返回用户是否确认。
//
// Deprecated: 请改用 charm.land/huh/v2 的 huh.NewConfirm()。
//
//	var confirmed bool
//	err := huh.NewConfirm().Title(prompt).Value(&confirmed).Run()
func Confirm(prompt string) (bool, error) {
	var yesRx = regexp.MustCompile("^(?:y(?:es)?)$")
	var noRx = regexp.MustCompile("^(?:n(?:o)?)$")
	promptLabel := fmt.Sprintf("%s Yes [y/yes], No [n/no]", prompt)
	validate := func(input string) error {
		input = strings.ToLower(input)
		if !yesRx.MatchString(input) && !noRx.MatchString(input) {
			return errors.New("invalid input, please enter 'y', 'yes', 'n', or 'no'")
		}
		return nil
	}

	templates := &promptui.PromptTemplates{
		Prompt:  "{{ .  }} ",
		Valid:   "{{ . | green }} ",
		Invalid: "{{ . | red }} ",
		Success: "{{ . | green }} ",
	}

	promptObj := promptui.Prompt{
		Label:     promptLabel,
		Templates: templates,
		Validate:  validate,
	}
	result, err := promptObj.Run()
	if err != nil {
		return false, err
	}
	result = strings.ToLower(result)
	if yesRx.MatchString(result) {
		return true, nil
	}
	return false, nil
}
