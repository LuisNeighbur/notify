package main

import (
	"fmt"
	"os"
)

const version = "1.0.0"

func printUsage() {
	fmt.Println("notify - Ejecuta comandos y notifica por Telegram al terminar")
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  notify <comando> [argumentos...]    Ejecutar comando y notificar")
	fmt.Println("  notify config                       Configurar bot de Telegram")
	fmt.Println("  notify test                         Enviar mensaje de prueba")
	fmt.Println("  notify version                      Mostrar versión")
	fmt.Println("  notify help                         Mostrar esta ayuda")
	fmt.Println()
	fmt.Println("Ejemplos:")
	fmt.Println("  notify ./mi_script.sh")
	fmt.Println("  notify make build")
	fmt.Println("  notify \"sleep 60 && echo done\"")
	fmt.Println("  notify python train_model.py --epochs 100")
	fmt.Println()
	fmt.Println("Variables de entorno (opcionales):")
	fmt.Println("  NOTIFY_TELEGRAM_TOKEN    Token del bot de Telegram")
	fmt.Println("  NOTIFY_TELEGRAM_CHAT_ID  ID del chat donde enviar notificaciones")
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "help", "-h", "--help":
		printUsage()
		os.Exit(0)

	case "version", "-v", "--version":
		fmt.Printf("notify version %s\n", version)
		os.Exit(0)

	case "config":
		if err := RunConfigWizard(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)

	case "test":
		config, err := LoadConfig()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Enviando mensaje de prueba...")
		if err := SendTelegramMessage(config, "🔔 Mensaje de prueba desde notify"); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Mensaje enviado correctamente")
		os.Exit(0)

	default:
		// Execute command
		runCommand(os.Args[1:])
	}
}

func runCommand(args []string) {
	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error cargando configuración: %v\n", err)
		os.Exit(1)
	}

	// Execute command
	result, err := RunCommand(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error ejecutando comando: %v\n", err)
		os.Exit(1)
	}

	// Send notification
	message := FormatNotification(result)
	if err := SendTelegramMessage(config, message); err != nil {
		fmt.Fprintf(os.Stderr, "\n⚠️  Error enviando notificación: %v\n", err)
	}

	// Exit with the same code as the executed command
	os.Exit(result.ExitCode)
}
