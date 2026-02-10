package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "github.com/mattn/go-sqlite3"
    "github.com/skip2/go-qrcode"
)

func main() {
	dbLog := waLog.Stdout("Database", "DEBUG", true)
	container, err := sqlstore.New(context.Background(), "sqlite3", "file:wacli.db?_foreign_keys=on", dbLog)
	if err != nil {
		panic(err)
	}

	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		panic(err)
	}
	
	clientLog := waLog.Stdout("Client", "DEBUG", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if client.Store.ID == nil {
        qrChan, _ := client.GetQRChannel(context.Background())
		if err := client.Connect(); err != nil {
			panic(err)
		}
		
        for evt := range qrChan {
			if evt.Event == "code" {
				fmt.Println("QR Code received! Saving to qr.png...")
                err := qrcode.WriteFile(evt.Code, qrcode.Medium, 512, "qr.png")
                if err != nil {
                    fmt.Println("Error saving QR:", err)
                } else {
                    fmt.Println("Saved qr.png")
                    fmt.Printf("MEDIA: %s/qr.png\n", os.Getenv("PWD")) // Signal to OpenClaw to show it
                }
			} else {
				fmt.Println("QR Event:", evt.Event)
			}
		}

		// Wait for login
		select {
		case <-ctx.Done():
			return
		}
	} else {
		fmt.Println("Already logged in.")
	}
}
