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

package app

import (
	"chaos/internal/agent"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"uuid"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/gopxl/beep/v2/speaker"
)

type app struct {
	pet   *mygo.Window
	panel *petPanel
	self  *mygo.Window

	page          *ui.Signal[string]
	userInput     *ui.Signal[string]
	baseUrl       *ui.Signal[string]
	apiKey        *ui.Signal[string]
	model         *ui.Signal[string]
	workSpace     *ui.Signal[string]
	sessions      *ui.Signal[[]agent.Session]
	histories     *ui.Signal[[]agent.History]
	waiting       *ui.Signal[bool]
	streamMessage *ui.Signal[string]
	petDestroyed  *ui.Signal[bool]
	permission    *ui.Signal[string]

	modelConfig agent.ModelConfig
	agentConfig agent.AgentConfig

	historiesWithID []struct {
		SessionID   uuid.UUID         `json:"session_id"`
		Histories   []agent.History   `json:"histories"`
		AgentConfig agent.AgentConfig `json:"agent"`
	}

	stopChan chan struct{}

	agent        *agent.Agent
	agentContext context.Context
	cancelFunc   context.CancelFunc
}

func newApp() *app {
	ctx, cancelFunc := context.WithCancel(context.Background())
	var modelConfig agent.ModelConfig
	var agent_ *agent.Agent
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		panic(err)
	}
	data, err := os.ReadFile(fmt.Sprintf("%s/model.json", dir))
	if err == nil {
		err = json.Unmarshal(data, &modelConfig)
		if err != nil {
			log.Fatal(err)
		} else {
			agent_ = agent.NewAgent(ctx, modelConfig)
		}
	} else {
		agent_ = nil
	}

	var historiesWithID []struct {
		SessionID   uuid.UUID         `json:"session_id"`
		Histories   []agent.History   `json:"histories"`
		AgentConfig agent.AgentConfig `json:"agent"`
	}
	data, err = os.ReadFile(fmt.Sprintf("%s/histories.json", dir))
	if err == nil {
		err = json.Unmarshal(data, &historiesWithID)
		if err != nil {
			log.Fatal(err)
		}
	}

	var sessions []agent.Session
	data, err = os.ReadFile(fmt.Sprintf("%s/sessions.json", dir))
	if err == nil {
		err = json.Unmarshal(data, &sessions)
		if err != nil {
			log.Fatal(err)
		}
	}

	return &app{
		pet:           nil,
		self:          nil,
		panel:         nil,
		page:          ui.NewSignal("new_chat"),
		userInput:     ui.NewSignal(""),
		waiting:       ui.NewSignal(false),
		streamMessage: ui.NewSignal(""),
		petDestroyed:  ui.NewSignal(false),
		permission:    ui.NewSignal("信任"),
		workSpace:     ui.NewSignal("未选择工作目录"),
		baseUrl:       ui.NewSignal(modelConfig.BaseUrl),
		apiKey:        ui.NewSignal(modelConfig.ApiKey),
		model:         ui.NewSignal(modelConfig.Model),

		sessions:  ui.NewSignalFunc(sessions, slices.Equal),
		histories: ui.NewSignalFunc([]agent.History{}, slices.Equal),

		modelConfig:     modelConfig,
		historiesWithID: historiesWithID,

		agent:        agent_,
		agentContext: ctx,
		cancelFunc:   cancelFunc,
	}
}

func (a *app) view() {
	sidebarWidth := ui.NewSignal[float32](220)
	renaming := ui.NewSignal(false)
	newSessionName := ui.NewSignal("")
	var newSessionID uuid.UUID

	ui.Watch(a.page.Get, func(text, prev string) {
		if prev == "new_chat" && text != "new_chat" {
			return
		}
		a.stopChat()
	})

	ui.Column().Style(page).Children(func() {
		ui.Row().Style(titlebar).DragWindow().Children(func() {
			ui.Image(icon).Style(s.Of(s.Height(25), s.Width(25)))
			ui.Text("Chaos").Style(title)
		})
		ui.Divider()
		ui.Split(sidebarWidth, func() {
			ui.Sidebar(a.page, func() {
				ui.SidebarSection("", nil, func() {
					ui.SidebarItem("new_chat", newChatSVG, "新建对话").OnClick(func() {
						a.page.Set("new_chat")
						a.histories.Set([]agent.History{})
						a.userInput.Set("")

						a.workSpace.Set("未选择工作目录")
						a.permission.Set("信任")
						a.agentConfig = agent.AgentConfig{
							WorkSpace:  "未选择工作目录",
							Permission: "信任",
						}
					})
					ui.SidebarItem("setting", settingSVG, "设置")
				})

				ui.SidebarSection("会话", nil, func() {
					ui.ScrollView().Children(func() {
						ui.For(a.sessions, func(session agent.Session) uuid.UUID {
							return session.ID
						}, func(session agent.Session) {
							ui.SidebarItem(session.ID.String(), nil, session.Name).OnClick(func() {
								a.page.Set(session.ID.String())
								a.histories.Set(func() []agent.History {
									for _, v := range a.historiesWithID {
										if v.SessionID == session.ID {
											a.agentConfig = v.AgentConfig
											a.workSpace.Set(a.agentConfig.WorkSpace)
											a.permission.Set(a.agentConfig.Permission)
											return v.Histories
										}
									}
									return []agent.History{}
								}())
							}).ContextMenu(func(m *ui.Menu) {
								m.Item("重命名").OnClick(func() {
									renaming.Set(true)
									newSessionID = session.ID
								})
								m.Item("删除").OnClick(func() {
									a.sessions.Update(func(s []agent.Session) []agent.Session {
										newS := make([]agent.Session, 0, len(s))
										for _, v := range s {
											if v.ID != session.ID {
												newS = append(newS, v)
											}
										}
										return newS
									})
									for i := range a.historiesWithID {
										if a.historiesWithID[i].SessionID == session.ID {
											a.historiesWithID = append(a.historiesWithID[:i], a.historiesWithID[i+1:]...)
											break
										}
									}

									a.saveSessions()
									if a.page.Peek() == session.ID.String() {
										a.histories.Set([]agent.History{})
										a.page.Set("new_chat")
									}
									a.saveHistory(true, &session.ID)
								})
							})
						})
					})
				})
			}).Style(s.Of(s.Size(s.Fill)))
		}, func() {
			ui.DynamicOn(a.page.Get, func(page string) {
				switch page {
				case "setting":
					a.settingPage()
				default:
					a.chatPage()
				}
			})
		}).Limits(ui.SplitLimits{SecondMin: float32(a.self.Bounds().Width / 2), FirstMin: 120}).Style(s.Of(s.Height(s.Fill), s.Width(s.Fill)))
	})

	ui.Dialog(renaming, func(panel ui.Element) {
		panel.Label("重命名")
		ui.Text("重命名").Style(title)
		ui.TextInput(newSessionName).OnSubmit(func() {
			if strings.TrimSpace(newSessionName.Peek()) == "" {
				return
			}
			a.sessions.Update(func(s []agent.Session) []agent.Session {
				newS := make([]agent.Session, len(s))
				copy(newS, s)
				for i := range newS {
					if newS[i].ID == newSessionID {
						newS[i].Name = newSessionName.Peek()
						break
					}
				}
				return newS
			})
			newSessionName.Set("")
			renaming.Set(false)
			a.saveSessions()
		})
		ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.End))).Children(func() {
			ui.Button("取消").OnClick(func() { renaming.Set(false) })
			ui.Button("确定").OnClick(func() {
				a.sessions.Update(func(s []agent.Session) []agent.Session {
					newS := make([]agent.Session, len(s))
					copy(newS, s)
					for i := range newS {
						if newS[i].ID == newSessionID {
							newS[i].Name = newSessionName.Peek()
							break
						}
					}
					return newS
				})
				newSessionName.Set("")
				renaming.Set(false)
				a.saveSessions()
			})
		})
	})
}

func (a *app) chatPage() {
	theme := ui.Current().Theme()

	ui.Watch(a.permission.Get, func(text, _ string) {
		a.agentConfig.Permission = a.permission.Peek()
	})

	ui.Column().Style(s.Of(s.Size(s.Fill), s.Padding(10), s.Gap(10))).Children(func() {
		ui.ScrollView().FollowEnd().Style(s.Of(s.Height(s.Fill), s.Gap(10))).Children(func() {
			ui.List(a.histories, func(history agent.History) uuid.UUID { return history.ID }, func(history agent.History, r ui.ListRow) {
				if history.Role == "user" {
					ui.Row().Children(func() {
						ui.Text(history.Content).Style(userBubble)
					}).Style(s.Of(s.Width(s.Fill), s.Justify(s.End), s.Padding(0, 15, 0, 0))).Selectable()
				} else if history.Role == "assistant" {
					ui.Row().Children(func() {
						markdown.View(history.Content, &markdown.Options{}).Style(assistantBubble)
					}).Style(s.Of(s.Width(s.Fill), s.Justify(s.Start))).Selectable()
				} else {
					ui.Row().Children(func() {
						ui.Text("调用工具...").Style(assistantBubble)
					}).Style(s.Of(s.Width(s.Fill), s.Justify(s.Start))).Selectable()
				}
			}).Style(s.Of(s.Gap(10)))
			ui.Show(a.waiting, func() {
				ui.Row().Style(s.Of(s.Justify(s.Start), s.Width(s.Fill))).Children(func() {
					ui.Column().Children(func() {
						ui.Show(func() bool { return a.streamMessage.Get() == "" }, func() {
							ui.Spinner()
						})
						markdown.Stream(a.streamMessage, func() bool { return !a.waiting.Get() }, &markdown.Options{})
					}).Style(assistantBubble)
				})
			})
		})
		ui.Column().Style(s.Of(
			s.Radius(20),
			s.Background(theme.Background),
			s.BorderWidth(1),
			s.BorderColor(theme.Border),
			s.Padding(10),
			s.Gap(5),
		)).Children(func() {
			ui.TextArea(a.userInput).Placeholder("聊点什么...")
			ui.Row().Style(s.Of(s.Justify(s.SpaceBetween))).Children(func() {
				ui.Row().Children(func() {
					ui.Button(a.workSpace).Style(s.Of(s.Background(s.Transparent), s.BorderWidth(0))).OnClick(func() {
						dirs, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
							Title:     "选择工作目录",
							Directory: true,
							Multiple:  false,
						})
						if err == nil && len(dirs) > 0 {
							dir := dirs[0]
							a.workSpace.Set(dir)
							a.agentConfig.WorkSpace = dir
						}
					})
					ui.Select(a.permission, []string{"询问", "信任"}).Tooltip(func() string {
						if a.permission.Get() == "询问" {
							return "所有操作执行前都会询问"
						} else if a.permission.Get() == "信任" {
							return "所有操作将不会询问"
						}
						return ""
					}).Style(s.Of(s.Background(s.Transparent), s.BorderWidth(0)))
				})
				ui.Show(func() bool { return !a.waiting.Get() }, func() {
					ui.PrimaryButton("").Disabled(func() bool { return strings.TrimSpace(a.userInput.Get()) == "" }).Label("Send").Children(func() {
						ui.Icon(sendSVG)
					}).OnClick(func() {
						a.streamMessage.Set("")
						if a.page.Peek() == "new_chat" {
							var newName string
							if runeInput := []rune(a.userInput.Peek()); len(runeInput) > 10 {
								newName = string(runeInput[:8])
							} else {
								newName = a.userInput.Peek()
							}
							newID := uuid.New()
							a.sessions.Update(func(s []agent.Session) []agent.Session {
								newS := make([]agent.Session, len(s), len(s)+1)
								copy(newS, s)
								newS = append(newS, agent.Session{Name: newName, ID: newID})
								return newS
							})
							a.page.Set(newID.String())
							a.streamMessage.Set("")

							a.agentConfig = agent.AgentConfig{
								WorkSpace:  a.workSpace.Peek(),
								Permission: a.permission.Peek(),
							}

							a.saveSessions()
						}
						a.histories.Update(func(h []agent.History) []agent.History {
							newH := make([]agent.History, len(h), len(h)+2)
							copy(newH, h)
							newH = append(newH, agent.History{
								ID:      uuid.New(),
								Role:    "user",
								Content: a.userInput.Peek(),
							})
							return newH
						})

						a.userInput.Set("")
						id, err := uuid.Parse(a.page.Peek())
						if err == nil {
							a.saveHistory(false, &id)
						}

						a.waiting.Set(true)
						stopChan := make(chan struct{})
						a.stopChan = stopChan

						input, _ := json.Marshal(a.histories.Peek())
						c := ui.Current()

						if err == nil {
							config := a.agentConfig
							go a.Chat(c, input, id, config)
						}
					})
				})
				ui.Show(a.waiting, func() {
					ui.Button("").Style(dangerButton).Children(func() {
						ui.Icon(stopSVG)
					}).OnClick(a.stopChat)
				})
			})
		})
	})
}

func (a *app) settingPage() {
	current := ui.Current()
	general := ui.NewSignal(false)
	model := ui.NewSignal(false)
	pet_ := ui.NewSignal(false)
	showPet := ui.NewSignal(a.pet.IsVisible())
	var theme *ui.Signal[string]
	if current.Theme().Dark {
		theme = ui.NewSignal("Dark")
	} else {
		theme = ui.NewSignal("Light")
	}

	apiKeyError := ui.NewMemo(func() string {
		if v := a.apiKey.Get(); v != "" && !strings.HasPrefix(v, "sk-") {
			return "sk-***********"
		}
		return ""
	})

	saveDisable := ui.NewMemo(func() bool {
		m := agent.ModelConfig{
			Model:   a.model.Get(),
			ApiKey:  a.apiKey.Get(),
			BaseUrl: a.baseUrl.Get(),
		}
		return m == a.modelConfig
	})

	ui.Effect(func() {
		if a.petDestroyed.Get() {
			showPet.Set(false)
		}
	})

	ui.Accordion(func() {
		ui.AccordionItem("常规", general, func() {
			ui.Row().Children(func() {
				ui.Text("主题: ")
				ui.Select(theme, []string{"Dark", "Light"}).Label("主题").OnChange(func() {
					var t *ui.Theme
					if theme.Get() == "Dark" {
						t = ui.DarkTheme()
						a.panel.dark.Set(true)
					} else {
						t = ui.LightTheme()
						a.panel.dark.Set(false)
					}
					current.SetTheme(t)
				})
			}).Style(s.Of(s.Gap(10)))
		}).Style(s.Of(s.Gap(10)))
		ui.AccordionItem("模型", model, func() {
			ui.Form(func() {
				ui.Field("base url", func() { ui.TextInput(a.baseUrl).Placeholder("https://example.com/chat") }).Description("需要兼容OpenAI的API")
				ui.Field("api key", func() { ui.TextInput(a.apiKey).Password(true).Placeholder("sk-***********") }).Error(apiKeyError)
				ui.Field("model", func() { ui.TextInput(a.model).Placeholder("模型名称") })
			})
			ui.Row().Style(s.Of(s.Gap(10))).Children(func() {
				ui.Button("恢复").OnClick(func() {
					a.model.Set(a.modelConfig.Model)
					a.apiKey.Set(a.modelConfig.ApiKey)
					a.baseUrl.Set(a.modelConfig.BaseUrl)
				}).Disabled(saveDisable)
				ui.PrimaryButton("").Children(func() {
					ui.Icon(saveSVG)
					ui.Text("保存")
				}).Disabled(saveDisable).OnClick(func() {
					dir, err := mygo.App.Path(mygo.PathUserData)
					if err != nil {
						log.Fatal(err)
						return
					}
					f, err := os.Create(fmt.Sprintf("%s/model.json", dir))
					if err != nil {
						log.Fatal(err)
						return
					}
					defer f.Close()

					config := agent.ModelConfig{BaseUrl: a.baseUrl.Peek(), ApiKey: a.apiKey.Peek(), Model: a.model.Peek()}
					data, err := json.Marshal(config)
					if err != nil {
						log.Fatal(err)
						return
					}

					_, err = f.Write(data)
					if err != nil {
						log.Fatal(err)
					}
					a.modelConfig = config
					a.agent = agent.NewAgent(a.agentContext, config)
					saveDisable.Set(true)
				})
			})
		}).Style(s.Of(s.Gap(10)))
		ui.AccordionItem("桌宠", pet_, func() {
			ui.Switch(showPet, "显示桌宠").Disabled(a.petDestroyed).OnClick(func() {
				if a.pet.IsVisible() {
					a.pet.Hide()
					a.panel.self.Hide()
					showPet.Set(false)
					a.panel.playing.Set(false)
					speaker.Clear()
					oldGIF := a.panel.pet.gif.Peek()
					a.panel.pet.gif.Set(changeGIF())
					oldGIF.Close()
				} else {
					a.pet.Show()
					showPet.Set(true)
				}
			})
		}).Style(s.Of(s.Gap(10)))
	}).Style(s.Of(s.Padding(10), s.Size(s.Fill)))
}

func (a *app) saveSessions() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		panic(err)
	}
	data, err := json.Marshal(a.sessions.Peek())
	f, err := os.Create(fmt.Sprintf("%s/sessions.json", dir))
	if err != nil {
		log.Fatal(err)
		return
	}
	defer f.Close()

	_, err = f.Write(data)
	if err != nil {
		log.Fatal(err)
		return
	}
}

func (a *app) saveHistory(delete bool, id *uuid.UUID) {
	if delete && id != nil {
		for i := range a.historiesWithID {
			if a.historiesWithID[i].SessionID == *id {
				a.historiesWithID = append(a.historiesWithID[:i], a.historiesWithID[i+1:]...)
				break
			}
		}
	} else {
		has := false
		for i := range a.historiesWithID {
			if a.historiesWithID[i].SessionID.String() == a.page.Peek() {
				a.historiesWithID[i].Histories = a.histories.Peek()
				a.historiesWithID[i].AgentConfig = a.agentConfig
				has = true
				break
			}
		}
		if !has {
			a.historiesWithID = append(a.historiesWithID, struct {
				SessionID   uuid.UUID         `json:"session_id"`
				Histories   []agent.History   `json:"histories"`
				AgentConfig agent.AgentConfig `json:"agent"`
			}{
				SessionID:   *id,
				Histories:   a.histories.Peek(),
				AgentConfig: a.agentConfig,
			})
		}
	}

	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		panic(err)
	}
	f, err := os.Create(fmt.Sprintf("%s/histories.json", dir))
	if err != nil {
		log.Fatal(err)
		return
	}
	defer f.Close()

	data, err := json.Marshal(a.historiesWithID)
	if err != nil {
		log.Fatal(err)
		return
	}
	_, err = f.Write(data)
	if err != nil {
		log.Fatal(err)
	}
}

func (a *app) Chat(c *ui.Context, input []byte, id uuid.UUID, agentConfig agent.AgentConfig) {
	toolCalled, outputs := a.agent.Chat(string(input), func(token string) bool {
		select {
		case <-a.stopChan:
			if strings.TrimSpace(a.streamMessage.Peek()) != "" {
				c.Post(func() {
					a.waiting.Set(false)
					a.histories.Update(func(h []agent.History) []agent.History {
						newH := make([]agent.History, len(h), len(h)+2)
						copy(newH, h)
						newH = append(newH, agent.History{
							ID:      uuid.New(),
							Role:    "assistant",
							Content: a.streamMessage.Peek(),
						})
						return newH
					})
					a.streamMessage.Set("")
					a.saveHistory(false, &id)
				})
			}
			return true
		default:
			c.Post(func() {
				a.streamMessage.Update(func(s string) string {
					return s + token
				})
			})
		}
		return false
	}, agentConfig)
	c.Post(func() {
		if strings.TrimSpace(a.streamMessage.Peek()) != "" {
			a.histories.Update(func(h []agent.History) []agent.History {
				newH := make([]agent.History, len(h), len(h)+2)
				copy(newH, h)
				newH = append(newH, agent.History{
					ID:      uuid.New(),
					Role:    "assistant",
					Content: a.streamMessage.Peek(),
				})
				return newH
			})
			a.streamMessage.Set("")
			a.saveHistory(false, &id)
		}
	})

	if toolCalled {
		var historyOutputs []agent.History
		for _, v := range outputs {
			if strings.TrimSpace(v) != "" {
				historyOutputs = append(historyOutputs, agent.History{
					ID:      uuid.New(),
					Role:    "tool",
					Content: "工具执行结果:" + v,
				})
			}
		}
		c.Post(func() {
			a.histories.Update(func(h []agent.History) []agent.History {
				newH := make([]agent.History, len(h), len(h)+len(outputs))
				copy(newH, h)
				newH = append(newH, historyOutputs...)

				return newH
			})

			a.saveHistory(false, &id)
			data, err := json.Marshal(a.histories.Peek())
			if err == nil {
				go a.Chat(c, data, id, agentConfig)
			}
		})
	} else {
		c.Post(func() {
			a.waiting.Set(false)
		})
	}
}

func (a *app) stopChat() {
	a.cancelFunc()
	a.waiting.Set(false)
	if a.stopChan != nil {
		close(a.stopChan)
		a.stopChan = nil
	}

	a.agentContext, a.cancelFunc = context.WithCancel(context.Background())
	a.agent = agent.NewAgent(a.agentContext, a.modelConfig)
}
