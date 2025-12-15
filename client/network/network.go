package network

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

// ReceiveMessages 接收伺服器訊息
func ReceiveMessages(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("\n伺服器已斷開連線")
			os.Exit(0)
		}
		fmt.Print(message)
	}
}
