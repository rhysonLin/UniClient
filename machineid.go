package main

import (
    "bytes"
    "fmt"
    "os/exec"
    "strings"
)

// GetMachineID 调用 wmic 获取 Windows 机器 UUID
func GetMachineID() (string, error) {
    cmd := exec.Command("wmic", "csproduct", "get", "uuid")
    var out bytes.Buffer
    cmd.Stdout = &out

    if err := cmd.Run(); err != nil {
        return "", fmt.Errorf("run wmic error: %w", err)
    }

    // 解析输出，通常第一行是 "UUID"，第二行是实际值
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
