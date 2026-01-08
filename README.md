# notify

CLI tool that executes commands and sends Telegram notifications when they finish.

## Installation

```bash
# Build
go build -o notify

# Install system-wide (optional)
sudo mv notify /usr/local/bin/
```

## Configuration

### 1. Create a Telegram Bot

1. Open Telegram and search for `@BotFather`
2. Send `/newbot`
3. Follow the instructions to name your bot
4. **Save the token** that BotFather gives you

### 2. Get Your Chat ID

1. Send any message to your new bot
2. Visit in your browser:
   ```
   https://api.telegram.org/bot<YOUR_TOKEN>/getUpdates
   ```
3. Look for the field `"chat":{"id": XXXXXXX}` - that number is your Chat ID

### 3. Configure notify

Run the configuration wizard:

```bash
notify config
```

Or use environment variables:

```bash
export NOTIFY_TELEGRAM_TOKEN="your_token_here"
export NOTIFY_TELEGRAM_CHAT_ID="your_chat_id_here"
```

## Usage

```bash
# Run a script
notify ./my_script.sh

# Run a command with arguments
notify make build

# Run commands with pipes (use quotes)
notify "cat file.txt | grep error"

# Train a model and get notified when done
notify python train.py --epochs 100

# Test the connection
notify test
```

## Commands

| Command | Description |
|---------|-------------|
| `notify <cmd>` | Execute command and notify when done |
| `notify config` | Interactive configuration wizard |
| `notify test` | Send a test message |
| `notify help` | Show help |
| `notify version` | Show version |

## Notification Content

- Status (success/failure)
- Command executed
- Machine hostname
- Process duration
- Exit code
- Last 20 lines of output

## Notification Example

```
✅ Command completed

📋 Command: make build
🖥️ Host: my-server
⏱️ Duration: 2m 34s
📤 Exit code: 0

📄 Output (last 20 lines):
```
Building...
Done!
```
```

## Configuration Files

Configuration is stored at: `~/.config/notify/config.json`

## License

MIT
