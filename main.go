package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
)

func main() {
	for {
		fmt.Println("\033[H\033[2J")

		fmt.Println("=== MONITOR DE DESEMPENHO GO ===")
		fmt.Printf("Horário: %s\n", time.Now().Format("15:02:03"))
		fmt.Println("---------------------------------")

		cpuPercent, _ := cpu.Percent(time.Second, false)
		fmt.Printf("CPU: %2f%%\n", cpuPercent[0])

		vMem, _ := mem.VirtualMemory()
		fmt.Printf("RAM: %.2f%% (Livre: %v MB / Total: %v MB)\n",
		vMem.UsedPercent,
			vMem.Available/1024/1024,
			vMem.Total/1024/1024)

		dUsage, _ := disk.Usage("/")
		fmt.Printf("Disco: %.2f%% (Livre: %v GB)\n",
		dUsage.UsedPercent,
		dUsage.Free/1024/1024/1024)

		fmt.Println("----------------------------------------")
		fmt.Println("Pressione ctrl + C para sair.")

		time.Sleep(time.Second * 1)
	}
}
