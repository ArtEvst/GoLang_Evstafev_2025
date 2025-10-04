package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	conn, err := net.DialTimeout("tcp", "google.com:80", 5*time.Second)
	if err != nil {
		if netErr, ok := err.(net.Error); ok {
			if netErr.Timeout() {
				fmt.Println("Connection timed out")
			} else if netErr.Temporary() {
				fmt.Println("Temporary network error")
			} else {
				fmt.Printf("Network error: %v\n", err)
			}
		} else {
			fmt.Printf("Connection error: %v\n", err)
		}
	}
	defer conn.Close()

	fmt.Println("Connection established successfully!")
}
