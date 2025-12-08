//go:build windows

package main

import (
    "bytes"
    "fmt"
    "os/exec"
    "strings"
)

// Windows: 用 wmic 拿 UUID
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
