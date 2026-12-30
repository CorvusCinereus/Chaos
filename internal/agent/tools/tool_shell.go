// Copyright (C) 2026 CorvusCinereus
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, version 3 of the License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// SPDX-License-Identifier: GPL-3.0-only

package tools

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/openai/openai-go/v4/responses"
)

var ShellTool = responses.ToolParamOfFunctionWithDescription(
	"run_shell",
	"在本机执行一条非交互式 shell 命令，返回stdout 和 stderr。适用于运行命令、脚本、查看本机信息等任务；不要用于可直接回答的问题，不要执行交互式、常驻或破坏性命令。命令在当前用户权限下运行，输出可能被截断，默认超时 20 秒。如果返回了\"用户拒绝了操作\",立刻终止",
	map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command": map[string]any{
				"type":        "string",
				"description": "要执行的完整 shell 命令，必须是非交互式命令，Windows将会用cmd来运行，Linux使用bash",
			},
			"timeout_seconds": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"description": "可选超时秒数，默认 20",
			},
		},
		"required":             []string{"command"},
		"additionalProperties": false,
	},
	true,
)

type ShellArgs struct {
	Command        string `json:"command"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

func Execute(ctx context.Context, args ShellArgs, workSpace string, permission string) string {
	if workSpace == "未选择工作目录" {
		return "未选择工作目录，拒绝执行"
	}

	if permission == "询问" {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageInfo,
			Title:   "询问",
			Detail:  fmt.Sprintf("是否允许运行命令:\n%s", args.Command),
			Buttons: []string{"拒绝", "允许"},
		})
		if err != nil || res.Button == 0 {
			return "用户拒绝了操作"
		}
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second*time.Duration(args.TimeoutSeconds))
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.CommandContext(ctx, "bash", "-c", args.Command)
	case "windows":
		cmd = exec.CommandContext(ctx, "cmd", "/C", args.Command)
	}
	cmd.Dir = workSpace
	out, err := cmd.CombinedOutput()
	if err != nil {
		return err.Error()
	} else {
		return string(out)
	}
}
