package main

import (
    "bytes"
    "fmt"
    "os/exec"
    "strings"
)

// 这里单独复制一份 GetMachineID，跟主程序的逻辑一样，但这是一个独立的小工具，不依赖上级目录的代码
func GetMachineID() (string, error) {
    cmd := exec.Command("wmic", "csproduct", "get", "uuid")
    var out bytes.Buffer
    cmd.Stdout = &out

    if err := cmd.Run(); err != nil {
        return "", fmt.Errorf("run wmic error: %w", err)
    }

    lines := strings.Split(out.String(), "\n")
    if len(lines) < 2 {
        return "", fmt.Errorf("unexpected wmic output: %q", out.String())
    }

    uuid := strings.TrimSpace(lines[1])
    if uuid == "" {
        return "", fmt.Errorf("empty uuid from wmic")
    }
    return uuid, nil
}

func main() {
    id, err := GetMachineID()
    if err != nil {
        fmt.Println("获取机器 UUID 失败：", err)
    } else {
        fmt.Println("当前机器 UUID：", id)
    }

    fmt.Println()
    fmt.Println("请将上面的 UUID 截图或复制发送给我们。")
    fmt.Println("按回车键退出程序...")

    var dummy string
    fmt.Scanln(&dummy) // 等待用户按回车
}
