package main

import (
	"fmt"
	"net"
	"os"
	
	"./config"
	"./network"
)

func main() {
	// 讀取配置檔案
	cfg, err := config.Load("config.cfg")
	if err != nil {
		fmt.Println("Error loading config:", err.Error())
		os.Exit(1)
	}

	// 監聽指定埠
	listener, err := net.Listen("tcp", ":8888")
	if err != nil {
		fmt.Println("Error listening:", err.Error())
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("TCP Server 正在監聽 :8888...")

	// 持續接受客戶端連線
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err.Error())
			continue
		}

		fmt.Printf("客戶端已連線: %s\n", conn.RemoteAddr().String())
		
		// 為每個客戶端啟動一個goroutine處理
		go network.HandleClient(conn, cfg)
	}
}
