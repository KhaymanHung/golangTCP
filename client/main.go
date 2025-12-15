package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	
	"./config"
	"./crypto"
	"./network"
)

func main() {
	// 讀取配置檔案
	cfg, err := config.Load("config.cfg")
	if err != nil {
		fmt.Println("Error loading config:", err.Error())
		os.Exit(1)
	}

	// 連線到伺服器
	address := fmt.Sprintf("%s:%s", cfg.ServerIP, cfg.ServerPort)
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println("Error connecting:", err.Error())
		os.Exit(1)
	}
	defer conn.Close()

	fmt.Printf("已連線到伺服器: %s\n", address)
	fmt.Println("請輸入訊息 (輸入 'quit' 離開):")

	// 啟動goroutine接收伺服器回應
	go network.ReceiveMessages(conn)

	// 從標準輸入讀取並發送訊息
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		message := scanner.Text()
		
		if strings.ToLower(strings.TrimSpace(message)) == "quit" {
			fmt.Println("離開客戶端...")
			break
		}

		// 加密訊息
		encryptedMessage, err := crypto.Encrypt(message, cfg.EncryptionKey)
		if err != nil {
			fmt.Println("Error encrypting:", err.Error())
			continue
		}

		// 發送加密訊息到伺服器
		_, err = conn.Write([]byte(encryptedMessage + "\n"))
		if err != nil {
			fmt.Println("Error sending:", err.Error())
			break
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err.Error())
	}
}
