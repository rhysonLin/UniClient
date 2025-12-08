package main

import (
    "bytes"
    "fmt"
    "net/http"
)

const apiURL = "https://example.com/your-api" 
// 待替换接口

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
