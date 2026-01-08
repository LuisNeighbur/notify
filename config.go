package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	TelegramToken  string `json:"telegram_token"`
	TelegramChatID string `json:"telegram_chat_id"`
}

func getConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "notify", "config.json")
}

func LoadConfig() (*Config, error) {
	config := &Config{}

	// First try environment variables
	config.TelegramToken = os.Getenv("NOTIFY_TELEGRAM_TOKEN")
	config.TelegramChatID = os.Getenv("NOTIFY_TELEGRAM_CHAT_ID")

	// If environment variables are set, use them
	if config.TelegramToken != "" && config.TelegramChatID != "" {
		return config, nil
	}

	// Otherwise, try config file
	configPath := getConfigPath()
	if configPath == "" {
		return nil, fmt.Errorf("no se pudo determinar el directorio home")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("configuración no encontrada. Ejecuta 'notify config' para configurar")
		}
		return nil, fmt.Errorf("error leyendo configuración: %w", err)
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("error parseando configuración: %w", err)
	}

	if config.TelegramToken == "" || config.TelegramChatID == "" {
		return nil, fmt.Errorf("configuración incompleta. Ejecuta 'notify config' para configurar")
	}

	return config, nil
}

func SaveConfig(config *Config) error {
	configPath := getConfigPath()
	if configPath == "" {
		return fmt.Errorf("no se pudo determinar el directorio home")
	}

	// Create directory if it doesn't exist
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("error creando directorio de configuración: %w", err)
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("error serializando configuración: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("error guardando configuración: %w", err)
	}

	return nil
}

func RunConfigWizard() error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== Configuración de Notify ===")
	fmt.Println()
	fmt.Println("Necesitas crear un bot de Telegram:")
	fmt.Println("1. Abre Telegram y busca @BotFather")
	fmt.Println("2. Envía /newbot y sigue las instrucciones")
	fmt.Println("3. Copia el token que te da BotFather")
	fmt.Println()

	fmt.Print("Token del bot de Telegram: ")
	token, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("error leyendo token: %w", err)
	}
	token = strings.TrimSpace(token)

	if token == "" {
		return fmt.Errorf("el token no puede estar vacío")
	}

	fmt.Println()
	fmt.Println("Ahora necesitas tu Chat ID:")
	fmt.Println("1. Envía cualquier mensaje a tu bot en Telegram")
	fmt.Println("2. Visita: https://api.telegram.org/bot" + token + "/getUpdates")
	fmt.Println("3. Busca el campo 'chat':{'id': XXXXXXX}")
	fmt.Println()

	fmt.Print("Chat ID: ")
	chatID, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("error leyendo chat ID: %w", err)
	}
	chatID = strings.TrimSpace(chatID)

	if chatID == "" {
		return fmt.Errorf("el chat ID no puede estar vacío")
	}

	config := &Config{
		TelegramToken:  token,
		TelegramChatID: chatID,
	}

	if err := SaveConfig(config); err != nil {
		return err
	}

	fmt.Println()
	fmt.Println("Configuración guardada en:", getConfigPath())
	fmt.Println("Probando conexión...")

	// Test by sending a message
	err = SendTelegramMessage(config, "🔔 Notify configured successfully!")
	if err != nil {
		fmt.Println("⚠️  Error enviando mensaje de prueba:", err)
		fmt.Println("Verifica tu token y chat ID")
		return err
	}

	fmt.Println("✅ ¡Mensaje de prueba enviado! Revisa tu Telegram")
	return nil
}
