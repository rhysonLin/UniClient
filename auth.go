package main

import "fmt"

// 本机UUID
const allowedMachineID = "0296F6F8-B09D-A604-BCDE-107C61D399DD"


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
