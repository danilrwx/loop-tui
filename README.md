<div align="center">

<img src="docs/img/logo.svg" width="96" alt="loop">

# Loop and Mattermost in your terminal.

Follow threads, find unread chats, and reply with Vim-style navigation.
Runs on Linux, macOS, and OpenBSD.

[![ci](https://github.com/danilrwx/loop-tui/actions/workflows/ci.yml/badge.svg)](https://github.com/danilrwx/loop-tui/actions/workflows/ci.yml)
[![go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![license](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)
[![release](https://img.shields.io/github/v/release/danilrwx/loop-tui?label=release)](https://github.com/danilrwx/loop-tui/releases/latest)

[Install](#install) · [Connect to your server](#connect-to-your-server) · [What you can do](#what-you-can-do) · [Keys and setup](docs/usage.md)

</div>

## Install

Available for Linux, macOS, and OpenBSD.

```sh
curl -fsSL https://raw.githubusercontent.com/danilrwx/loop-tui/main/scripts/install.sh | sh
~/.local/bin/loop --demo
```

The installer checks the archive’s SHA-256 checksum and installs `loop` (interface) and `loopd` (background notifications) to `~/.local/bin`. Set `LOOP_INSTALL_DIR` to choose another directory. On Linux, the installer also installs and enables a user systemd service for background notifications when user systemd is available. Configure noninteractive login and install `notify-send` for notifications to work. The demo uses fictional chats offline. [Download a release archive](https://github.com/danilrwx/loop-tui/releases/latest) · [Build from source](CONTRIBUTING.md)

![Loop TUI showing favorites, unread chats, a Markdown table, and an open thread](docs/demo.png)

## Connect to your server

```sh
~/.local/bin/loop --server https://chat.example.org
```

On a server with single sign-on, sign in through a browser:

```sh
~/.local/bin/loop --server https://chat.example.org --login
```

Loop prints an address. Open it in a browser, on this computer or another, and sign in as usual; then paste the address of the page the browser ends on. The session is kept in a private file on this machine, and `loop` and `loopd` use it from then on. Run `loop --login` again when it expires.

Otherwise, enter an access token for the server when prompted. You can set `LOOP_SERVER` and pass the token through `LOOP_TOKEN` for noninteractive startup. Your administrator controls whether personal access tokens are available. [Mattermost token documentation](https://docs.mattermost.com/developers/integrate/reference/personal-access-token) An existing Matterhorn browser SSO configuration is still reused for its configured server.

## What you can do

- **Follow conversations.** Switch between favorites, unread chats, followed threads, and mentions.
- **Search and reply.** Find chats by name or username, search messages, and keep drafts across restarts.
- **Work with attachments.** Pick files by path, paste screenshots, and preview images in Kitty or Sixel terminals.

Thread and activity features depend on the server’s API. Desktop notifications use `notify-send` where available.

[Keyboard shortcuts and setup](docs/usage.md) · [Apache 2.0 license](LICENSE)

Loop TUI shares terminal components with [Telega](https://github.com/danilrwx/telega).
