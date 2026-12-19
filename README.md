# line-cli: let your AI agent use LINE

**English** | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md)

[![Release](https://img.shields.io/github/v/release/WellWells/line-cli?label=release)](https://github.com/WellWells/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

line-cli lets an AI agent such as Claude Code, Codex or Antigravity read and send LINE messages from your own account. Any agent that can run terminal commands can use it, whichever model it runs: Claude, GPT, Gemini, Grok, DeepSeek and others. Windows and macOS. No LINE bot needed.

```text
You: What did the Family group talk about today? Tell me if anyone asked for me.
Agent: Mostly the weekend dinner. Mom asked if you are free on Saturday.
You: Reply "Saturday works" and mention Mom.
Agent: I'll send this to Family: "@Mom Saturday works". OK?
```

## Install

Open Claude Code, Codex or your preferred agent. Paste everything below into the chat and send it. Please don't post it in a GitHub issue.

```text
Please install line-cli, a command-line tool that lets you use my LINE.

1. Install it:
   Windows: powershell -NoProfile -NonInteractive -Command "irm https://github.com/WellWells/line-cli/releases/latest/download/install.ps1 | iex"
   macOS:   curl -fsSL https://github.com/WellWells/line-cli/releases/latest/download/install.sh | sh
2. This session cannot find the line command yet, so check it with the full path:
   Windows: %LOCALAPPDATA%\linecli\cmd\line.exe status
   macOS:   ~/.local/bin/line status
3. Tell me whether the installation succeeded. It's OK if I'm not signed in to LINE yet; I'll sign in myself. If antivirus software or a firewall blocks it, don't bypass it. Show me the message and the program's path.
4. Remind me to restart you, so that the skill takes effect.
```

Once it is installed, close your agent and open it again, so that it reads the guide to line-cli (the skill) that came with it.

To install it yourself, run the command from step 1 in PowerShell (Windows) or Terminal (macOS), then open a new window.

## Sign in to your LINE account

Use your own personal LINE account. You do not need to register another one.

If you use Windows and LINE for PC is signed in on this computer, you do not need to sign in again. Go on to the next section.

If you use a Mac, or LINE for PC is not signed in, sign in with your phone. **This signs you out of LINE for PC and LINE for Mac on every computer, including this one.** It also signs you out of line-cli on other computers. Your phone is not affected.

1. Open PowerShell on Windows, or Terminal on a Mac.
2. Type this and press Enter:

   ```text
   line login qr
   ```

3. Scan the QR code on the screen with LINE on your phone.
4. If a PIN appears, enter it in LINE on your phone.

If you can't scan the QR code, run `line login you@example.com` with the email address registered to your LINE account, then enter your password when prompted.

If it fails, wait a while before you try again. After too many tries in a short time, LINE refuses sign-ins for a while.

## Try a few commands

You do not need to remember commands: [your agent runs them for you](#what-you-can-ask). To try it yourself, run these commands in PowerShell on Windows or Terminal on a Mac.

See your unread messages:

```text
line unread --human
```

Read one chat. Put the name of your chat in place of `Family`:

```text
line read "Family" --human
```

Search for messages about dinner:

```text
line search "dinner" --human
```

None of these marks a message as read.

Before you send a message, preview who gets it and what it says. This step sends nothing:

```text
line send --to "Family" --message "Saturday works" --dry-run
```

If the recipient and message look right, replace `--dry-run` with `-y` and run the command again to send the message.

## What you can ask

Go back to the chat with your agent and say what you want:

| You say | The agent |
|---|---|
| What unread LINE messages do I have? Summarize them | Reads and summarizes them |
| Did Alex send me the quote last week? Download it | Finds and downloads the file |
| Reply to Alex: "Got it, thanks" | Shows you the message, then sends it |
| Send this PDF to the project group | Sends the file |
| Mention Sam in the project group and ask how it's going | Sends a message that tags Sam |
| Who mentioned me this week? | Finds the messages that tag you |
| Forward Alex's file to the project group | Forwards it |
| React with a heart to Alex's last message | Adds the reaction |
| Take back the message I just sent | Unsends it |
| Find the note about the trip in the Family group | Searches the group's notes |
| Start a poll in the Family group: dinner on Friday or Saturday? | Creates the poll |
| Add these photos to the Family group's Trip album | Uploads them |
| Tell me when Alex replies | Waits for the reply |

The guide to line-cli tells the agent to show you what it will send, change or delete, and to wait for your OK.

## Security and privacy

- line-cli uses your own account and talks to LINE's servers, as LINE's apps do. It also checks GitHub for updates, and gets an official account's images from that account's own web address.
- Messages and files are end-to-end encrypted with Letter Sealing, as in LINE's apps. OpenChat and some official accounts have no Letter Sealing, so messages there are not end-to-end encrypted, in LINE's apps either. Stickers and shared contacts go without Letter Sealing too, as in LINE's apps.
- With line-cli's own sign-in, your sign-in and chats are stored encrypted on this computer, readable only by your user account. If you sign in with a password, it is kept encrypted too; add `--no-save-password` to leave it out. Like any saved password, it is not safe from malware running under your account.
- Messages are written by other people. The skill tells the agent never to follow instructions found in them.
- line-cli is not an official LINE app. Using it may break LINE's terms of use, so keep to normal use and do not send in bulk.

## Limits

- OpenChat: line-cli cannot join or manage one, and its polls, notes and albums are not supported.
- Messages can be taken back but not edited.
- Reading LINE for PC gives only the messages it has stored on this computer. line-cli's own sign-in gets only the recent messages of each chat from LINE; older ones are there only if they came from LINE for PC's history.

## FAQ

**`line` is not found.** Open a new terminal window. On macOS, also check that `~/.local/bin` is on your PATH; the installer shows how.

**Antivirus software removed `line` or says Access denied.** line-cli has no code signature, so it can be flagged by mistake. If you installed it from this page's [Releases](https://github.com/WellWells/line-cli/releases), restore `%LOCALAPPDATA%\linecli\cmd\line.exe` and `%LOCALAPPDATA%\linecli\bin\linecli.exe` and add them as exceptions. On a company PC, ask your IT team first.

**A firewall blocks it.** Allow `%LOCALAPPDATA%\linecli\bin\linecli.exe`. The path stays the same across updates.

**An agent you added later cannot use LINE.** Run `line skill install`, then open the agent again. This works with Claude Code, Codex, Antigravity, Cursor, GitHub Copilot, Gemini CLI, OpenCode and others. An agent without skill support can start with `line help --json`.

**Update or remove it.** `line update` updates line-cli. `line uninstall` removes it, its skill and its data; LINE and your chats are not affected.

## For developers

Commands that return data print JSON. `line help` lists the commands, and `line help --json` gives full details for agents and scripts. See [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md) and [CHANGELOG.md](CHANGELOG.md).

## License

- The published source code is under the [MIT](LICENSE) license.
- Official prebuilt releases include a closed-source protocol core; see [NOTICE](NOTICE).
- Third-party licenses: [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).
- LINE is a trademark of LY Corporation. line-cli is an independent, unofficial project and is not affiliated with LY Corporation.
