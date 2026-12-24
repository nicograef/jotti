package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nicograef/jotti/windows/relay/transport"
)

// version wird beim Release per -ldflags "-X main.version=vX.Y.Z" gesetzt.
var version = "dev"

const nurServerHinweis = "HINWEIS: Dieses Programm ist nur fuer Vereine mit eigenem jotti-Server. jotti.exe druckt selbst;\n" +
	"  mit beiden kommt jeder Bon doppelt. Wer jotti.exe nutzt, schliesst dieses Fenster."

func main() {
	config, err := transport.LoadConfig(envWithFileFallback(loadEnvFile()))
	if err != nil {
		// Beim Doppelklick schliesst das Konsolenfenster beim Exit sofort — die
		// Konfigurationsmeldung waere unlesbar. Deshalb auf Enter warten.
		fmt.Printf("jotti Print-Relay %s\n\n", version)
		fmt.Printf("Konfigurationsfehler: %v\n", err)
		fmt.Println("Bitte RELAY_BACKEND_URL und RELAY_AUTH_TOKEN in der .env-Datei neben jotti-relay.exe setzen.")
		fmt.Println(nurServerHinweis)
		waitForEnter()
		os.Exit(1)
	}

	fmt.Println(nurServerHinweis)
	log.Printf("jotti Print-Relay %s gestartet | Backend: %s | Poll: %ds", version, config.BackendURL, config.PollSeconds)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := transport.Run(ctx, config); err != nil {
		log.Printf("Relay beendet: %v", err)
		return
	}
	log.Printf("Shutdown-Signal empfangen. Beende.")
}

func waitForEnter() {
	fmt.Print("\nEnter druecken zum Schliessen ...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
