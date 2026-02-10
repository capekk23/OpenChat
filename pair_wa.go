package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "github.com/mattn/go-sqlite3"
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
		// No ID stored, new login
		if err := client.Connect(); err != nil {
			panic(err)
		}
		
		time.Sleep(5 * time.Second)

		fmt.Println("Requesting pairing code for: +420605917887")
		code, err := client.PairPhone(context.Background(), "+420605917887", true, whatsmeow.PairClientChrome, "OpenClaw (ThinkPad)")
		if err != nil {
			panic(err)
		}
		fmt.Printf("\nYour Pairing Code: %s\n\n", code)

		// Wait for login
		select {
		case <-ctx.Done():
			return
		}
	} else {
		fmt.Println("Already logged in.")
	}
}
