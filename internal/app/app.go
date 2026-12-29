package app

import (
	"chaos/internal/agent"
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
	"github.com/ncruces/zenity"
)

type app struct {
	pet   *mygo.Window
	panel *petPanel
	self  *mygo.Window

	page         *ui.Signal[string]
	userInput    *ui.Signal[string]
	workSpace    *ui.Signal[string]
	baseUrl      *ui.Signal[string]
	apiKey       *ui.Signal[string]
	model        *ui.Signal[string]
	sessions     *ui.Signal[[]agent.Session]
	histories    *ui.Signal[[]*agent.History]
	petDestroyed *ui.Signal[bool]
	permission   *ui.Signal[string]

	modelConfig agent.ModelConfig
}

func newApp() *app {
	var modelConfig agent.ModelConfig
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		panic(err)
	}
	data, err := os.ReadFile(fmt.Sprintf("%s/model.json", dir))
	if err == nil {
		err = json.Unmarshal(data, &modelConfig)
		if err != nil {
			log.Fatal(err)
		}
	}

	return &app{
		pet:          nil,
		self:         nil,
		panel:        nil,
		page:         ui.NewSignal("new_chat"),
		userInput:    ui.NewSignal(""),
		workSpace:    ui.NewSignal("无工作目录"),
		petDestroyed: ui.NewSignal(false),
		permission:   ui.NewSignal("自动"),
		baseUrl:      ui.NewSignal(modelConfig.BaseUrl),
		apiKey:       ui.NewSignal(modelConfig.ApiKey),
		model:        ui.NewSignal(modelConfig.Model),

		sessions: ui.NewSignalFunc([]agent.Session{}, slices.Equal),
		histories: ui.NewSignalFunc([]*agent.History{}, func(a, b []*agent.History) bool {
			return len(a) == len(b) && a[len(a)-1].Content == b[len(b)-1].Content
		}),

		modelConfig: modelConfig,
	}
}

func (a *app) view() {
	sidebarWidth := ui.NewSignal[float32](220)
	renaming := ui.NewSignal(false)
	newSessionName := ui.NewSignal("")
	var newSessionID uuid.UUID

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
						a.userInput.Set("")
					})
					ui.SidebarItem("setting", settingSVG, "设置")
				})

				ui.SidebarSection("会话", nil, func() {
					ui.ScrollView().Children(func() {
						ui.For(a.sessions, func(session agent.Session) uuid.UUID {
							return session.ID
						}, func(session agent.Session) {
							ui.SidebarItem(session.ID.String(), nil, session.Name).ContextMenu(func(m *ui.Menu) {
								m.Item("重命名").OnClick(func() {
									renaming.Set(true)
									newSessionID = session.ID
								})
								m.Item("删除").OnClick(func() {
									a.sessions.Update(func(s []agent.Session) []agent.Session {
										newS := make([]agent.Session, len(s)-1)
										for _, v := range s {
											if v.ID != session.ID {
												newS = append(newS, v)
											}
										}
										return newS
									})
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
			})
		})
	})
}

func (a *app) chatPage() {
	theme := ui.Current().Theme()

	ui.Column().Style(s.Of(s.Size(s.Fill), s.Padding(10))).Children(func() {
		ui.ScrollView().Style(s.Of(s.Height(s.Fill))).Children(func() {
			ui.For(a.histories, func(history *agent.History) string { return history.Content }, func(history *agent.History) {
				// TODO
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
						dir, err := zenity.SelectFile(zenity.Filename(""), zenity.Directory())
						if err == nil {
							a.workSpace.Set(dir)
						}
					})
					ui.Select(a.permission, []string{"询问", "自动"}).Tooltip(func() string {
						if a.permission.Get() == "询问" {
							return "所有操作执行前都会询问"
						} else if a.permission.Get() == "自动" {
							return "在工作目录内的操作不会询问"
						}
						return ""
					}).Style(s.Of(s.Background(s.Transparent), s.BorderWidth(0)))
				})
				ui.PrimaryButton("").Disabled(func() bool { return a.userInput.Get() == "" }).Label("Send").Children(func() {
					ui.Icon(sendSVG)
				}).OnClick(func() {
					if a.page.Peek() == "new_chat" {
						var newName string
						if len(a.userInput.Peek()) > 10 {
							newName = a.userInput.Peek()[:10]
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

						a.userInput.Set("")
					}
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
	showPet := ui.NewSignal(true)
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
				})
			})
		}).Style(s.Of(s.Gap(10)))
		ui.AccordionItem("桌宠", pet_, func() {
			ui.Switch(showPet, "显示桌宠").Disabled(a.petDestroyed).OnClick(func() {
				if a.pet.IsVisible() {
					a.pet.Hide()
					showPet.Set(false)
				} else {
					a.pet.Show()
					showPet.Set(true)
				}
			})
		}).Style(s.Of(s.Gap(10)))
	}).Style(s.Of(s.Padding(10), s.Size(s.Fill)))
}
