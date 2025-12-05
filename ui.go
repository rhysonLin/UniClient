package main

import (
    "fyne.io/fyne/v2"
    "fyne.io/fyne/v2/app"
    "fyne.io/fyne/v2/container"
    "fyne.io/fyne/v2/widget"
)

// AppUI 把界面相关放到一个结构体里
type AppUI struct {
    app        fyne.App
    window     fyne.Window
    authorized bool

    statusLabel  *widget.Label
    machineLabel *widget.Label
    resultEntry  *widget.Entry
    callButton   *widget.Button
}

// NewAppUI 构造函数，传入授权信息
func NewAppUI(machineID string, authorized bool, initErr error) *AppUI {
    a := app.New()
    w := a.NewWindow("UniClient")

    ui := &AppUI{
        app:        a,
        window:     w,
        authorized: authorized,
        statusLabel:  widget.NewLabel(""),
        machineLabel: widget.NewLabel(""),
        resultEntry:  widget.NewMultiLineEntry(),
    }

    ui.resultEntry.SetPlaceHolder("接口返回内容会显示在这里...")

    // 根据授权情况设置初始显示
    if initErr != nil {
        ui.statusLabel.SetText("获取机器码失败，程序无法验证授权。")
        ui.machineLabel.SetText("错误信息: " + initErr.Error())
    } else {
        ui.machineLabel.SetText("当前机器 UUID: " + machineID)
        if authorized {
            ui.statusLabel.SetText("授权状态：✅ 通过（仅限本机使用）")
        } else {
            ui.statusLabel.SetText("授权状态：❌ 未通过（这不是授权的机器）")
        }
    }

    // “读取接口”按钮
    ui.callButton = widget.NewButton("读取接口", ui.onCallAPI)
    if !authorized {
        ui.callButton.Disable()
    }

    content := container.NewVBox(
        ui.statusLabel,
        ui.machineLabel,
        ui.callButton,
        widget.NewLabel("接口返回："),
        ui.resultEntry,
    )

    w.SetContent(content)
    w.Resize(fyne.NewSize(600, 400))

    return ui
}

// Run 启动 UI 循环
func (ui *AppUI) Run() {
    ui.window.ShowAndRun()
}

// onCallAPI 按钮点击事件
func (ui *AppUI) onCallAPI() {
    if !ui.authorized {
        ui.resultEntry.SetText("未授权或机器不匹配，本程序仅限指定机器使用。")
        return
    }

    ui.resultEntry.SetText("正在调用接口，请稍候...")
    data, err := CallAPI()
    if err != nil {
        ui.resultEntry.SetText("调用接口失败：\n" + err.Error())
        return
    }
    ui.resultEntry.SetText("接口返回：\n" + data)
}
