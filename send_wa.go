package main

import (
	"context"
	"fmt"
	"os"
    "strings"

	"go.mau.fi/whatsmeow"
    "go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "github.com/mattn/go-sqlite3"
    "google.golang.org/protobuf/proto"
	waProto "go.mau.fi/whatsmeow/binary/proto"
)

func main() {
    if len(os.Args) < 3 {
        fmt.Println("Usage: go run send_wa.go <jid> <message>")
        os.Exit(1)
    }
    targetJID := os.Args[1]
    msgText := strings.Join(os.Args[2:], " ")

	dbLog := waLog.Stdout("Database", "WARN", true)
	container, err := sqlstore.New(context.Background(), "sqlite3", "file:wacli.db?_foreign_keys=on", dbLog)
	if err != nil {
		panic(err)
	}

	deviceStore, err := container.GetFirstDevice(context.Background())
	if err != nil {
		panic(err)
	}
	
	clientLog := waLog.Stdout("Client", "WARN", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	if err := client.Connect(); err != nil {
		panic(err)
	}

    jid, _ := types.ParseJID(targetJID)
    
    fmt.Printf("Sending to %s: %s\n", jid, msgText)
    
    _, err = client.SendMessage(context.Background(), jid, &waProto.Message{
		Conversation: proto.String(msgText),
	})
    
    if err != nil {
        panic(err)
    }
    
    fmt.Println("Message sent!")
    client.Disconnect()
}
