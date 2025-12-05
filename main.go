package main

func main() {
    machineID, authorized, err := InitAuth()
    ui := NewAppUI(machineID, authorized, err)
    ui.Run()
}
