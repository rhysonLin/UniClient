package main

import (
    "bytes"
    "fmt"
    "net/http"
)

const apiURL = "https://example.com/your-api" // TODO: 替换为你的真实接口地址

// CallAPI 调用后端接口，返回响应内容
func CallAPI() (string, error) {
    resp, err := http.Get(apiURL)
    if err != nil {
        return "", fmt.Errorf("http get error: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("bad status: %s", resp.Status)
    }

    buf := new(bytes.Buffer)
    if _, err = buf.ReadFrom(resp.Body); err != nil {
        return "", fmt.Errorf("read body error: %w", err)
    }

    return buf.String(), nil
}
