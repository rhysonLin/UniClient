//go:build darwin

package main

import (
    "bytes"
    "fmt"
    "os/exec"
    "regexp"
    "strings"
)

// macOS: 用 ioreg 拿 IOPlatformUUID（或你愿意改成序列号也行）
func GetMachineID() (string, error) {
    // 这个命令在 macOS 上拿到 IOPlatformUUID
    cmd := exec.Command("ioreg", "-rd1", "-c", "IOPlatformExpertDevice")
    var out bytes.Buffer
    cmd.Stdout = &out

    if err := cmd.Run(); err != nil {
        return "", fmt.Errorf("run ioreg error: %w", err)
    }

    text := out.String()
    // 例子："IOPlatformUUID" = "XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
    re := regexp.MustCompile(`"IOPlatformUUID"\s*=\s*"([^"]+)"`)
    match := re.FindStringSubmatch(text)
    if len(match) < 2 {
        return "", fmt.Errorf("cannot find IOPlatformUUID in ioreg output")
    }

    uuid := strings.TrimSpace(match[1])
    if uuid == "" {
        return "", fmt.Errorf("empty IOPlatformUUID")
    }

    return uuid, nil
}
