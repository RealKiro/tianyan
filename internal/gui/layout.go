//go:build windows || cgo

package gui

import (
	"fmt"
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// buildToolbar defines the 极域-style function icons (scrolled in one row).
func buildToolbar() []*iconBtn {
	defs := []struct {
		g, l string
		c    color.NRGBA
	}{
		{"▣", "屏幕广播", cBlue},
		{"◉", "语音广播", color.NRGBA{R: 30, G: 170, B: 200, A: 255}},
		{"▶", "网络影院", color.NRGBA{R: 235, G: 120, B: 60, A: 255}},
		{"▤", "学生演示", color.NRGBA{R: 60, G: 150, B: 230, A: 255}},
		{"◎", "监督控制", color.NRGBA{R: 70, G: 130, B: 220, A: 255}},
		{"✥", "全体遥控", color.NRGBA{R: 80, G: 160, B: 210, A: 255}},
		{"⇪", "文件分发", cGreen},
		{"⇩", "文件提交", color.NRGBA{R: 90, G: 170, B: 100, A: 255}},
		{"▥", "文件收集", color.NRGBA{R: 240, G: 170, B: 50, A: 255}},
		{"▧", "文件共享", color.NRGBA{R: 235, G: 185, B: 60, A: 255}},
		{"✋", "互动", color.NRGBA{R: 230, G: 120, B: 160, A: 255}},
		{"✎", "考试", color.NRGBA{R: 120, G: 130, B: 210, A: 255}},
		{"◇", "讨论", color.NRGBA{R: 150, G: 120, B: 210, A: 255}},
		{"▦", "共享白板", color.NRGBA{R: 60, G: 190, B: 180, A: 255}},
		{"⌘", "远程命令", color.NRGBA{R: 70, G: 90, B: 120, A: 255}},
		{"⚙", "远程设置", color.NRGBA{R: 90, G: 100, B: 120, A: 255}},
		{"▦", "班级管理", color.NRGBA{R: 60, G: 120, B: 190, A: 255}},
	}
	out := make([]*iconBtn, 0, len(defs))
	for _, d := range defs {
		out = append(out, &iconBtn{Glyph: d.g, Label: d.l, Color: d.c})
	}
	return out
}

func buildSidebar() []*sideBtn {
	// 极域 2026 旗舰版左侧顺序，Qt 外壳与内置回退界面保持一致。
	defs := []struct{ g, l string }{
		{"♟", "学生列表"}, {"⇪", "文件分发"}, {"⇩", "文件提交"}, {"▧", "文件共享"},
		{"⚙", "策略管理"}, {"▤", "课程报告"}, {"✎", "考试"}, {"▦", "共享白板"},
	}
	out := make([]*sideBtn, 0, len(defs))
	for _, d := range defs {
		out = append(out, &sideBtn{Glyph: d.g, Label: d.l})
	}
	return out
}

// ---------- title bar ----------
func (u *UI) titlebar(gtx layout.Context, up bool, status string) layout.Dimensions {
	h := gtx.Dp(36)
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillBox(gtx, cTitleBg, gtx.Constraints.Min.X, h, 0)
			line(gtx, cLine, gtx.Constraints.Min.X)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, h)}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						fillBox(gtx, cBlue, gtx.Dp(18), gtx.Dp(18), 4)
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return label(gtx, "眼", cWhite, 10, font.Bold)
						})
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						v := u.version
						if v == "" {
							v = "dev"
						}
						return label(gtx, "天眼电子教室 "+v, cText, 13, font.Bold)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						dot := cRed
						if up {
							dot = cGreen
						}
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								fillBox(gtx, dot, gtx.Dp(8), gtx.Dp(8), 4)
								return layout.Dimensions{Size: image.Pt(gtx.Dp(8), gtx.Dp(8))}
							}),
							layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return label(gtx, status, cTextSub, 11, font.Normal)
							}),
						)
					}),
				)
			})
		}),
	)
}

// ---------- menu bar ----------
func (u *UI) menuBar(gtx layout.Context) layout.Dimensions {
	h := gtx.Dp(26)
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillBox(gtx, cWhite, gtx.Constraints.Min.X, h, 0)
			line(gtx, cLine, gtx.Constraints.Min.X)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, h)}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, "文件(F)    视图(V)    远程(R)    控制(C)    系统(S)    工具(T)    帮助(H)", cTextSub, 11, font.Normal)
			})
		}),
	)
}

// ---------- toolbar ----------
func (u *UI) toolbarArea(gtx layout.Context, demo DemoInfo) layout.Dimensions {
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillBox(gtx, cPanelBg, gtx.Constraints.Min.X, gtx.Constraints.Min.Y, 0)
			line(gtx, cLine, gtx.Constraints.Min.X)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(6), Right: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				list := &layout.List{Axis: layout.Horizontal}
				return list.Layout(gtx, len(u.toolbar), func(gtx layout.Context, i int) layout.Dimensions {
					b := u.toolbar[i]
					b.Active = demo.Active && b.Label == "屏幕广播"
					return b.Layout(gtx)
				})
			})
		}),
	)
}

// ---------- main area: side strip | center | control center ----------
func (u *UI) mainArea(gtx layout.Context, students []Student, frames map[string][]byte, reqs []BroadcastReq, msgs []string) layout.Dimensions {
	totalH := gtx.Constraints.Max.Y
	sideW := gtx.Dp(56)
	ctrlW := gtx.Dp(260)
	if !u.showCtrl {
		ctrlW = gtx.Dp(34)
	}

	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return fixed(sideW, totalH, func(gtx layout.Context) layout.Dimensions {
				fillBox(gtx, cPanelBg, sideW, totalH, 0)
				list := &layout.List{Axis: layout.Vertical}
				return list.Layout(gtx, len(u.side), func(gtx layout.Context, i int) layout.Dimensions {
					b := u.side[i]
					b.Active = sidePageForLabel(b.Label) == u.page
					return b.Layout(gtx)
				})
			})(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.centerToolbar(gtx) }),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					vis := u.visibleStudents(students)
					switch u.page {
					case "files-dist":
						return u.infoPage(gtx, "文件分发",
							"选择文件后分发给选中学生（未选中时发给全体在线学生）。\n"+
								"内置窗口为精简回退界面：完整的分发面板由 Qt 原生外壳提供。\n"+
								"可先用命令行：teacher.exe 启动后由 Qt 外壳执行分发。")
					case "files-recv":
						return u.infoPage(gtx, "文件提交",
							"学生提交的作业保存在内核数据目录，可在 teacher.log 同级的 data 目录查看。\n"+
								"完整的收件面板由 Qt 原生外壳提供。")
					case "files-share":
						return u.infoPage(gtx, "文件共享",
							"把课件放入数据目录即可对学生共享。\n完整的共享面板由 Qt 原生外壳提供。")
					case "policy":
						return u.infoPage(gtx, "策略管理",
							"联网权限 / 键鼠控制 / U 盘访问等策略由右侧控制中心一键下发。\n"+
								"联网控制会保留局域网与教师通道，仅阻断公网访问（有线与无线同时生效）。")
					case "report":
						return u.infoPage(gtx, "课程报告",
							fmt.Sprintf("本节共 %d 台设备，在线 %d 台。\n完整的课堂报表与导出由 Qt 原生外壳提供。",
								len(students), countOnline(students)))
					case "exam":
						return u.infoPage(gtx, "考试",
							"开始考试会在学生机锁屏显示考试提示，结束后解除。\n"+
								"右侧控制中心的「黑屏肃静」可用于临时管控。")
					case "board":
						return u.infoPage(gtx, "共享白板",
							"共享白板在 Qt 原生外壳中提供：鼠标书写，笔迹实时同步到全体学生。\n"+
								"新加入的学生会自动补齐已有笔迹。")
					case "messages":
						return u.messagesPage(gtx, msgs)
					case "broadcast", "approval":
						return u.reqPage(gtx, reqs)
					default:
						return u.studentArea(gtx, vis, frames)
					}
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.centerFooter(gtx, students) }),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return fixed(ctrlW, totalH, func(gtx layout.Context) layout.Dimensions {
				if !u.showCtrl {
					fillBox(gtx, cPanelBg, ctrlW, totalH, 0)
					return u.collapseCtrl.Layout(gtx)
				}
				return u.controlCenter(gtx)
			})(gtx)
		}),
	)
}

func (u *UI) centerToolbar(gtx layout.Context) layout.Dimensions {
	h := gtx.Dp(38)
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillBox(gtx, cWhite, gtx.Constraints.Min.X, h, 0)
			line(gtx, cLine, gtx.Constraints.Min.X)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, h)}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						fillBox(gtx, cBlue, gtx.Dp(62), gtx.Dp(24), 12)
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return label(gtx, "所有成员", cWhite, 11, font.Medium)
						})
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(200)
						return material.Editor(labelTheme, &u.search, "🔍 搜索姓名 / IP / 编号").Layout(gtx)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.sortBtn.Layout(gtx) }),
				)
			})
		}),
	)
}

func (u *UI) centerFooter(gtx layout.Context, students []Student) layout.Dimensions {
	h := gtx.Dp(38)
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillBox(gtx, cWhite, gtx.Constraints.Min.X, h, 0)
			line(gtx, cLine, gtx.Constraints.Min.X)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, h)}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.selectAll.Layout(gtx) }),
					layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.viewGrid.Layout(gtx) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.viewList.Layout(gtx) }),
					layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.lockView.Layout(gtx) }),
					layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.zoomOut.Layout(gtx) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return label(gtx, "100%", cTextSub, 10, font.Normal) }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.zoomIn.Layout(gtx) }),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return label(gtx, fmt.Sprintf("👥 %s", statusCount(students)), cTextSub, 11, font.Normal)
					}),
				)
			})
		}),
	)
}

// ---------- status bar ----------
func (u *UI) statusbar(gtx layout.Context, students []Student, demo DemoInfo) layout.Dimensions {
	h := gtx.Dp(26)
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			fillBox(gtx, cTitleBg, gtx.Constraints.Min.X, h, 0)
			line(gtx, cLine, gtx.Constraints.Min.X)
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Min.X, h)}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				s := fmt.Sprintf("在线 %d / 共 %d 台 · 双击缩略图进入远程操控", countOnline(students), len(students))
				if u.statusMsg != "" {
					s = u.statusMsg + "   ·   " + s
				}
				if demo.Active {
					s += "   ● 广播中：" + demo.SourceName
				}
				return label(gtx, s, cTextSub, 11, font.Normal)
			})
		}),
	)
}

// ---------- pages ----------
func (u *UI) studentArea(gtx layout.Context, students []Student, frames map[string][]byte) layout.Dimensions {
	if len(students) == 0 {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return label(gtx, "未发现学生机 · 学生端启动后将自动出现在此处", cTextSub, 14, font.Normal)
		})
	}
	if u.listMode {
		return u.studentList(gtx, students)
	}
	return u.studentGrid(gtx, students, frames)
}

func (u *UI) studentList(gtx layout.Context, students []Student) layout.Dimensions {
	list := &layout.List{Axis: layout.Vertical}
	return list.Layout(gtx, len(students), func(gtx layout.Context, i int) layout.Dimensions {
		return u.studentRow(gtx, students[i])
	})
}

func (u *UI) studentGrid(gtx layout.Context, students []Student, frames map[string][]byte) layout.Dimensions {
	cols := 4
	rows := (len(students) + cols - 1) / cols
	list := &layout.List{Axis: layout.Vertical}
	return list.Layout(gtx, rows, func(gtx layout.Context, r int) layout.Dimensions {
		children := []layout.FlexChild{}
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if idx >= len(students) {
				break
			}
			s := students[idx]
			children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return u.studentCard(gtx, s, frames[s.ID])
			}))
		}
		return layout.Flex{}.Layout(gtx, children...)
	})
}

func (u *UI) studentCard(gtx layout.Context, s Student, jpg []byte) layout.Dimensions {
	cl := u.ensureRow(s.ID)
	selected := false
	u.client.mu.RLock()
	selected = u.client.Selected[s.ID]
	u.client.mu.RUnlock()
	border := cLine
	if selected {
		border = cBlue
	}
	return layout.Inset{Top: unit.Dp(4), Bottom: unit.Dp(4), Left: unit.Dp(4), Right: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return cl.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			fillRect(gtx, border, 6)
			return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2), Left: unit.Dp(2), Right: unit.Dp(2)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fillRect(gtx, cCardBg, 5)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return drawThumb(gtx, s.ID, jpg)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: unit.Dp(8), Right: unit.Dp(8), Top: unit.Dp(4), Bottom: unit.Dp(6)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							fg := cText
							if !s.Online {
								fg = cTextSub
							}
							return label(gtx, fmt.Sprintf("%s  %s", s.Name, s.IP), fg, 11, font.Medium)
						})
					}),
				)
			})
		})
	})
}

func (u *UI) studentRow(gtx layout.Context, s Student) layout.Dimensions {
	cl := u.ensureRow(s.ID)
	selected := false
	u.client.mu.RLock()
	selected = u.client.Selected[s.ID]
	u.client.mu.RUnlock()
	bg := cCardBg
	if selected {
		bg = cBlueSoft
	}
	return cl.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fillRect(gtx, bg, 5)
		return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10), Top: unit.Dp(7), Bottom: unit.Dp(7)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					dot := cGreen
					if !s.Online {
						dot = cTextSub
					}
					fillBox(gtx, dot, gtx.Dp(8), gtx.Dp(8), 4)
					return layout.Dimensions{Size: image.Pt(gtx.Dp(8), gtx.Dp(8))}
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return label(gtx, s.Name, cText, 12, font.Medium)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return label(gtx, s.IP, cTextSub, 11, font.Normal)
				}),
			)
		})
	})
}

func (u *UI) ensureRow(id string) *widget.Clickable {
	if c, ok := u.studentRows[id]; ok {
		return c
	}
	c := &widget.Clickable{}
	u.studentRows[id] = c
	return c
}

// infoPage renders a titled, multi-line hint for features whose full panel
// lives in the Qt shell (the Gio window is a compact fallback UI).
func (u *UI) infoPage(gtx layout.Context, title, body string) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(20), Bottom: unit.Dp(20), Left: unit.Dp(24), Right: unit.Dp(24)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, title, cText, 17, font.Bold)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, body, cTextSub, 13, font.Normal)
			}),
		)
	})
}

func (u *UI) messagesPage(gtx layout.Context, msgs []string) layout.Dimensions {
	list := &layout.List{Axis: layout.Vertical}
	return list.Layout(gtx, len(msgs), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10), Top: unit.Dp(3), Bottom: unit.Dp(3)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return label(gtx, "• "+msgs[len(msgs)-1-i], cText, 12, font.Normal)
		})
	})
}

func (u *UI) reqPage(gtx layout.Context, reqs []BroadcastReq) layout.Dimensions {
	return layout.Inset{Top: unit.Dp(16), Bottom: unit.Dp(16), Left: unit.Dp(16), Right: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		if len(reqs) == 0 {
			return label(gtx, "暂无学生广播请求", cTextSub, 13, font.Normal)
		}
		list := &layout.List{Axis: layout.Vertical}
		return list.Layout(gtx, len(reqs), func(gtx layout.Context, i int) layout.Dimensions {
			return label(gtx, reqs[i].Name+" 请求广播屏幕", cText, 12, font.Normal)
		})
	})
}

// ---------- control center ----------
func (u *UI) controlCenter(gtx layout.Context) layout.Dimensions {
	w := gtx.Constraints.Min.X
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			h := gtx.Dp(40)
			fillBox(gtx, cWhite, w, h, 0)
			line(gtx, cLine, w)
			return layout.Inset{Left: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return label(gtx, "控制中心", cText, 14, font.Bold)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			list := &layout.List{Axis: layout.Vertical}
			return list.Layout(gtx, len(u.ctrlRows)+1, func(gtx layout.Context, i int) layout.Dimensions {
				if i == len(u.ctrlRows) {
					return u.volumeBlock(gtx)
				}
				return u.ctrlRows[i].Layout(gtx)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return u.collapseCtrl.Layout(gtx)
			})
		}),
	)
}

func (u *UI) volumeBlock(gtx layout.Context) layout.Dimensions {
	return layout.Inset{Left: unit.Dp(10), Right: unit.Dp(10), Top: unit.Dp(12), Bottom: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		w := gtx.Constraints.Min.X
		if w <= 0 {
			w = gtx.Dp(220)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, "扬声器音量（拖动线性调节）", cText, 11, font.Medium)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				// material.Slider 用 Constraints.Min.X 作为轨道长度：必须显式给出
				// 面板宽度，否则轨道只有 24px，拖起来像"不线性"。
				return fixed(w, gtx.Dp(30), func(gtx layout.Context) layout.Dimensions {
					return material.Slider(labelTheme, &u.volSpeaker).Layout(gtx)
				})(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return label(gtx, fmt.Sprintf("当前 %d%%", int(u.volSpeaker.Value*100)), cTextSub, 10, font.Normal)
			}),
		)
	})
}
