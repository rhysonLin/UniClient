package main

import "fmt"

// 这里先写一个占位的 UUID
const allowedMachineID = "0296F6F8-B09D-A604-BCDE-107C61D399DD"

// InitAuth 启动时做授权初始化：返回 机器码 / 是否授权 / 错误
func InitAuth() (machineID string, authorized bool, err error) {
    machineID, err = GetMachineID()
    if err != nil {
        return "", false, fmt.Errorf("get machine id failed: %w", err)
    }

    if machineID == allowedMachineID {
        return machineID, true, nil
    }
    return machineID, false, nil
}
