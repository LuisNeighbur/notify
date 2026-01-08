package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

type CommandResult struct {
	Command   string
	ExitCode  int
	Duration  time.Duration
	Output    string
	Hostname  string
	Success   bool
}

func RunCommand(args []string) (*CommandResult, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("no se especificó ningún comando")
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	result := &CommandResult{
		Command:  strings.Join(args, " "),
		Hostname: hostname,
	}

	// Create the command
	var cmd *exec.Cmd
	if len(args) == 1 {
		// If single argument, execute with shell to support pipes and redirections
		cmd = exec.Command("sh", "-c", args[0])
	} else {
		cmd = exec.Command(args[0], args[1:]...)
	}

	// Buffer to capture output
	var outputBuffer bytes.Buffer

	// MultiWriter to write to both stdout/stderr and the buffer
	stdoutWriter := io.MultiWriter(os.Stdout, &outputBuffer)
	stderrWriter := io.MultiWriter(os.Stderr, &outputBuffer)

	cmd.Stdout = stdoutWriter
	cmd.Stderr = stderrWriter
	cmd.Stdin = os.Stdin

	// Measure execution time
	startTime := time.Now()
	err := cmd.Run()
	result.Duration = time.Since(startTime)

	// Capture output (last lines)
	result.Output = getLastLines(outputBuffer.String(), 20)

	// Get exit code
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitError.ExitCode()
		} else {
			result.ExitCode = 1
		}
		result.Success = false
	} else {
		result.ExitCode = 0
		result.Success = true
	}

	return result, nil
}

func getLastLines(s string, n int) string {
	lines := strings.Split(s, "\n")

	// Remove trailing empty lines
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}

	return strings.Join(lines[len(lines)-n:], "\n")
}

func FormatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

func FormatNotification(result *CommandResult) string {
	var sb strings.Builder

	// Status icon
	if result.Success {
		sb.WriteString("✅ Comando completado\n\n")
	} else {
		sb.WriteString("❌ Comando fallido\n\n")
	}

	// Command information
	sb.WriteString(fmt.Sprintf("📋 Comando: %s\n", result.Command))
	sb.WriteString(fmt.Sprintf("🖥️ Host: %s\n", result.Hostname))
	sb.WriteString(fmt.Sprintf("⏱️ Duración: %s\n", FormatDuration(result.Duration)))
	sb.WriteString(fmt.Sprintf("📤 Código de salida: %d\n", result.ExitCode))

	// Output if exists
	if result.Output != "" {
		sb.WriteString("\n📄 Output (last 20 lines):\n")
		sb.WriteString("```\n")
		// Truncate if too long for Telegram (limit ~4096 characters)
		output := result.Output
		if len(output) > 3000 {
			output = output[len(output)-3000:]
			output = "...(truncado)\n" + output
		}
		sb.WriteString(output)
		sb.WriteString("\n```")
	}

	return sb.String()
}
