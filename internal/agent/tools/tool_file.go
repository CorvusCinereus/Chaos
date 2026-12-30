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
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"github.com/egoist/mygo"
	"github.com/openai/openai-go/v4/responses"
)

var ReadFileTool = responses.ToolParamOfFunctionWithDescription(
	"read_file",
	"按照指定范围读取文件,返回读取到的的内容,内容超过会截断,如果返回了\"用户拒绝了操作\",立刻终止",
	map[string]any{
		"type": "object",
		"properties": map[string]any{
			"file": map[string]any{
				"type":        "string",
				"description": "要读取的文件,如果是工作目录内的文件请用\"./\"+相对路径,非工作目录的文件使用完整路径",
			},
			"offset": map[string]any{
				"type":        "integer",
				"minimum":     0,
				"description": "可选,从第几个字符开始读取，默认 0",
			},
			"length": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"description": "可选,读取多少字符，默认读到文件末尾",
			},
		},
		"required":             []string{"file"},
		"additionalProperties": false,
	},
	true,
)

var WriteFileTool = responses.ToolParamOfFunctionWithDescription(
	"write_file",
	"用内容覆盖文件,若文件不存在会创建后写入,返回是否成功,如果返回了\"用户拒绝了操作\",立刻终止",
	map[string]any{
		"type": "object",
		"properties": map[string]any{
			"file": map[string]any{
				"type":        "string",
				"description": "要写入的文件的完整路径",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "要写入的文件的内容",
			},
		},
		"required":             []string{"file", "content"},
		"additionalProperties": false,
	},
	true,
)

type ReadFileArgs struct {
	File   string `json:"file"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
}

type WriteFileArgs struct {
	File    string `json:"file"`
	Content string `json:"content"`
}

func ReadFile(args ReadFileArgs, workSpace string, permission string) string {
	file := args.File
	if strings.HasPrefix(file, "./") {
		file = path.Join(workSpace, file)
	}
	if permission == "询问" {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageInfo,
			Title:   "询问",
			Detail:  fmt.Sprintf("是否允许读取文件:\n%s", file),
			Buttons: []string{"拒绝", "允许"},
		})
		if err != nil || res.Button == 0 {
			return "用户拒绝了操作"
		}
	}

	f, err := os.Open(file)
	if err != nil {
		return err.Error()
	}
	defer f.Close()

	var length int64
	if args.Length == -1 {
		stat, err := f.Stat()
		if err != nil {
			return err.Error()
		}
		length = stat.Size()
	} else {
		length = args.Length
	}

	buf := make([]byte, length)

	n, err := f.ReadAt(buf, args.Offset)
	if err != nil && err != io.EOF {
		return err.Error()
	}
	if n > 8000 {
		return fmt.Sprintf("读取了%d字节数据，已截断\n文件内容:\n%s", n, string([]rune(string(buf))[:8000]))
	}
	return string(buf)
}

func WriteFile(args WriteFileArgs, workSpace string, permission string) string {
	file := args.File
	if strings.HasPrefix(file, "./") {
		file = path.Join(workSpace, file)
	}
	if permission == "询问" {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type:    mygo.MessageInfo,
			Title:   "询问",
			Detail:  fmt.Sprintf("是否允许写入文件:\n%s", file),
			Buttons: []string{"拒绝", "允许"},
		})
		if err != nil || res.Button == 0 {
			return "用户拒绝了操作"
		}
	}

	f, err := os.Create(file)
	if err != nil {
		return err.Error()
	}
	defer f.Close()

	_, err = f.WriteString(args.Content)
	if err != nil {
		return err.Error()
	}

	return "写入成功"
}
