# 🚀 Nando

A unified Go API wrapper that enables cross-platform deployment with a single codebase. Write once, deploy everywhere.

> [!WARNING]
> This project is under heavy maintenance and active development. Breaking changes may occur frequently as we work to improve and stabilize the API.

## 🎯 Overview

Nando simplifies multi-platform development by providing a unified API layer that wraps popular platforms like Discord, Slack, and others. Instead of writing separate implementations for each platform, write your code once using Nando's abstraction layer.

## ✨ Features

- Single API interface for multiple platforms
- Currently supports **multiple platforms**
- Type-safe implementations
- Easy to extend for new platforms
- Consistent error handling
- Platform-agnostic message handling

## 📦 Installation

```bash
go get -u vuelto.me/nando
```

> [!NOTE]
> Nando requires Go 1.18 or higher.

## 🔨 Usage

```go
package main

import (
	nando "vuelto.me/nando/api"
)

func main() {
	tk, err := nando.LoadFromEnv("token")
	if err != nil {
		panic(err)
	}

	gd, err := nando.LoadFromEnv("guildid")
	if err != nil {
		panic(err)
	}

	client, err := nando.NewNandoClient(nando.Config{
		Discord: nando.Platform{
			Enabled: true,
			Token:   tk,
			GuildID: gd,
			Prefix:  "!",
		},
	})

	client.Connect()

	// Optional, added this for fun
	client.BotRunningMessage = "yay :)"
	client.BotConnectingMessage = "cmon :|"
	client.BotClosingMessage = "awww :("

	client.HandleQuit()

```

## 🛠️ Supported Platforms

| Platform | Status | Package |
|----------|--------|---------|
| Discord  | ✅     | [discordgo](https://github.com/bwmarrin/discordgo) |
| Slack    | 📝     | Coming Soon |
| Telegram | 📝     | Coming Soon |
| Revolt   | 📝     | Coming Soon |
| Matrix   | 📝     | Coming Soon |
| IRC      | 📝     | Coming Soon |
| RCS      | 📝     | Coming Soon |

> [!NOTE]
> Platforms might be added or removed in the future. Some platforms may have certain limitations or restrictions.

### Status Legend
- 🚧 In Development
- 📝 Planned
- ✅ Finished

## 📚 Documentation

Detailed documentation and examples are currently in progress. Please refer to the __examples__ directory for usage examples.

> [!TIP]
> Use the [GoDoc](https://pkg.go.dev/vuelto.me/nando) page for API documentation. Use the [examples](examples) directory for usage examples.

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

> [!TIP]
> Use [`air`](https://github.com/air-verse/air) to hot-reload the test.go file while developing.

## 🐛 Known Issues

See the [Issues](https://github.com/vuelto-org/nando/issues) page for current bugs and feature requests.

## 📋 Roadmap

The roadmap is available in the [ROADMAP.md](ROADMAP.md) file.

## 📄 License

This project is licensed under the Vuelto License V1 - see the [LICENSE](license) file for details.

## ⭐ Support

If you find this project helpful, please consider giving it a star on GitHub!

## 📬 Contact

- Create an issue for bug reports or feature requests
- Reach out on Discord: [here](https://discord.gg/gZqdRXbbqg)

---

Made with ❤️ by Vuelto Team
