package network

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
	
	"../config"
	"../crypto"
)

// HandleClient 處理客戶端連線
func HandleClient(conn net.Conn, cfg *config.Config) {
	defer conn.Close()
	
	reader := bufio.NewReader(conn)
	
	for {
		// 讀取客戶端訊息（加密的）
		encryptedMessage, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("客戶端 %s 已斷開連線\n", conn.RemoteAddr().String())
			return
		}

		encryptedMessage = strings.TrimSpace(encryptedMessage)
		
		// 解密訊息
		message, err := crypto.Decrypt(encryptedMessage, cfg.EncryptionKey)
		if err != nil {
			fmt.Printf("解密錯誤 [%s]: %v\n", conn.RemoteAddr().String(), err)
			continue
		}

		fmt.Printf("收到訊息 [%s]: %s\n", conn.RemoteAddr().String(), message)

		// 回傳訊息給客戶端
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		response := fmt.Sprintf("[%s] Server 收到: %s\n", timestamp, message)
		
		_, err = conn.Write([]byte(response))
		if err != nil {
			fmt.Println("Error writing:", err.Error())
			return
		}
	}
}
