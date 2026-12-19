# Changelog

Versions follow `v1.x.y`: x for new features or other changes, y for bug fixes only.

## 1.7.0 - 2026-12-19 11:28

### Features

- `line read --around <id>` on an open chat message names who reacted to it

### Fixes

- Thread replies show the name of the person who wrote them, not an id
- With LINE for PC, a call is tried with the next sign-in when LINE refuses an old one
- With line-cli's own sign-in, sending and downloading files, photos and videos first tries the way LINE for PC does it
- When LINE has ended a sign-in, reading open chats and sending files stop at once and say so

## 1.6.0 - 2026-12-18 17:14

### Features

- `line forward`: forward a message to another chat
- `line send --sticker` and `line stickers`: send a sticker you own
- `line mark-read`: mark a chat as read
- `line announcements`: list, add and remove a chat's announcements
- `line groups`: create or rename a group, invite people or cancel invitations
- `line friend`: set a friend's nickname, favorite them or hide them
- Open chats: reply to a message, mention members, write in threads, send files, react and unsend
- Notes: search them, share one, and use those of one-to-one chats
- `line search --mention me`: find the messages that tag you
- `line chats --folder`: list the chats in one of your LINE for PC folders
- `line members` lists an open chat's members, and finds one with `--query`
- `line search` and `line members` take `--offline` to use only what is stored
- `line watch --changes`: also report messages that were unsent, edited, reacted to or read
- Messages show how many people read them, who reacted, sticker packages, contact ids and the text of cards
- With line-cli's own sign-in, thread replies you have read are kept and can be searched

### Changes

- `line unsend --dry-run` says when a message is probably too old to take back
- `--account` refuses an empty value, and two values that name different accounts
- `line accounts label` refuses a label that reads as `qr`, an email address or an account id

### Fixes

- With line-cli's own sign-in, hidden chats stay hidden and chats deleted on another device are removed
- Open messages whose key arrives with a later sign-in
- Open photos and videos LINE for PC could not open
- Photos, videos and files that could not be decrypted are marked as such
- `line search` finds message stickers by their words
- `line watch` in another window also shows what you send or change with line-cli
- Albums can be created, filled and deleted again, and deleting a photo that is not in the album is refused
- With line-cli's own sign-in, a write is not sent again when the connection drops before LINE answers
- With line-cli's own sign-in, `line watch` no longer stops hearing of new messages after another command of the same account sends something
- `line notes`, `line albums` and `line polls` accept `--account` after the command
- Downloaded videos, voice messages, and HEIC and AVIF photos get the right file extension

## 1.5.0 - 2026-12-17 02:11

### Features

- On Windows, use the chat history LINE for PC has on the same computer (`--no-pc-history` to skip)
- `line sync --from-pc`: replace an account's history with the one from LINE for PC
- `line login N`: sign in again with the saved password
- `line login ADDRESS --no-save-password` and `line accounts forget-password N`: do not keep the password, or delete it
- `line status`: show the number of stored messages and every account

### Changes

- When LINE for PC is signed in to the same account, read and send through it instead of signing it out
- Reading no longer signs in again by itself
- `line status`: `db_size` is now `db_size_bytes`

### Security

- Encrypt saved passwords in a separate file and limit access to the sign-in folder
- On macOS, keep the key for saved sign-ins off the command line
- Older versions cannot open saved sign-ins after this update
- Update Go and a network library for known security advisories

### Fixes

- Signing in again on a known computer no longer asks for a PIN each time
- Sync no longer blanks messages it already decrypted

## 1.4.2 - 2026-12-04 21:50

### Fixes

- With line-cli's own sign-in, people in your groups who are not your friends now show by name instead of by id in `members`, `read`, `search` and `unread`, as in LINE's apps. The next sync fetches the names an existing history lacks, once.

## 1.4.1 - 2026-12-04 10:43

### Fixes

- With line-cli's own sign-in, a failed sign-on to LINE's push channel now returns an error instead of a connection that never receives messages.
- Two libraries line-cli uses to decompress network data are updated for known security advisories (GO-2026-6888, GO-2026-6865).

### Other

- The README is shorter and written for people who let an AI agent use their LINE.
- The skill for AI agents lists the writes to group notes, albums and polls, and says when a message will not be end-to-end encrypted.

## 1.4.0 - 2026-12-04 01:07

### Features

- Sign in without LINE for PC: `line login qr` (scan a QR code with LINE on your phone) or `line login <email>` (password, then a PIN on your phone). line-cli signs in as a new device, keeps its own encrypted copy of your chats, and brings it up to date before each read. Every command works this way. LINE keeps an account signed in on one computer at a time, so this signs out LINE for PC or Mac on that account. LINE lists the sign-in under this computer's name among your devices, as it lists LINE for PC. If LINE ends the sign-in moments after making it, `line login` says so instead of reporting success and keeps the account in use before. Once LINE ends a sign-in, line-cli stops using it at once and never sends it to LINE again, since calls LINE keeps refusing can make it refuse your network for a while; `line login` signs in again. Sign-ins repeated soon get LINE to refuse them, so a password login LINE ended signs in again by itself only 30 minutes after a sign-in from that computer; `line login` signs in whenever you run it.
- `line sync` updates that copy on request; `--full` fetches it again.
- Several accounts: each sign-in is kept. `line accounts` lists them, `line accounts label` names them, `line switch` changes the one in use, and `--account` picks one for a single command. `--account all` reads every account in `chats`, `contacts`, `search`, `unread` and `find-file`.
- `line logout` signs an account out on LINE's server and asks whether to keep its chats on this computer. `line accounts relogin N off` stops a password sign-in from signing in again by itself.
- Group polls with `line polls`: read them with their results; make text or date polls, with photos for choices; vote, add choices, edit, share, close and delete.
- macOS: line-cli runs on macOS with its own sign-in. Install it with `install.sh`. macOS support is new; please report problems.
- `-h` on every command. `--human` shows `read`, `search`, `unread` and `status` for people, and `--fields` picks the JSON fields of `read`, `search`, `chats`, `contacts` and `members`.
- A message sticker shows the words its sender typed instead of only `[貼圖]`.
- With line-cli's own sign-in, the open chats you joined show in `chats`, `read`, `search` and `unread`. As in LINE for PC, a sync brings the list of open chats and their unread counts, and `read` gets an open chat's new messages when it opens the chat.
- `send` sends text to an open chat, from your profile in that community. Open chats have no Letter Sealing, so the message is not end-to-end encrypted.
- `send` sends text to a chat that does not use Letter Sealing, such as many official accounts, the way LINE's apps do: not encrypted, with a note. Files still need Letter Sealing.
- `download` gets the images, videos and files of open chats, and the images official accounts send. `preview` shows an official account's image preview.
- `send` sends a GIF as a photo; one that moves plays in the chat. `send --as-voice` sends a recording (AAC in an `.m4a` file) as a voice message.
- `notes edit` changes the text of your own text note.
- `line status` names the account it reads: line-cli's own sign-in, with its name, whether it signed in with a QR code or a password, and whether LINE ended it; or LINE for PC's.

### Fixes

- `read`, `unread`, `search` and `watch` stay accurate when another device marks a chat read partway, when messages share a millisecond, and when LINE rewrites a stored message. A read that LINE's database changed under twice fails with `DB_LOCKED` instead of mixing two versions.
- `find-file` leaves out unsent files and matches names the way `search` does.
- `send` with several files reports a file whose outcome is unknown as `uncertain`, not `failed`. A photo whose preview the file server did not keep with it is not sent. The duplicate check tells accounts and kinds of writes apart.
- Server error text no longer contains the access token. Only a rejected token moves on to the next one, and throttling is waited out.
- `download` asks again for a file whose download failed on its way.
- Deleting a note or a poll, or closing a poll, stops when LINE answers with a different one. Write previews escape control characters from LINE.
- Reading an open chat asks again when LINE closes the connection.
- line-cli reaches LINE's server as LINE for PC does: an account's calls share one connection, opened with LINE for PC's TLS and HTTP/2 settings.
- When LINE refuses a message because the recipient changed their key, `send` seals it to the new key and sends it once more. With line-cli's own sign-in, a send to a group that LINE has no key for makes one, as LINE's apps do.
- line-cli's own sign-in keeps the new access token LINE hands over, so it needs to renew less often.
- `--account all` keeps each account's connection to LINE apart.
- `albums` says when a group's album list stops at the page limit.
- `line login qr` signs in as LINE PC 26.6 does: with its QR code only, without asking LINE for automatic sign-in, and with a PIN only when LINE does not know the device.
- `send` stores a video on LINE's file server as a video, as LINE's apps do.
- With line-cli's own sign-in, new messages and the confirmation of a send come over LINE's push channel, as LINE for PC gets them, instead of asking LINE again and again. The open chat subscription on it is renewed before it runs out, as LINE for PC renews it, and taken anew when a renewal fails. A cancelled call ends the way LINE for PC ends one.

## 1.3.0 - 2026-11-26 14:50

### Features

- notes: read, write and download group notes and albums

### Fixes

- send: blank EXIF GPS anywhere in a JPEG

## 1.2.0 - 2026-11-15 23:29

### Features

- update: ask before installing a newer version, -y to skip

## 1.1.1 - 2026-11-15 22:56

### Fixes

- send: skip expired access tokens and use the live one

## 1.1.0 - 2026-11-06 16:03

### Other

- readme: add English and Japanese READMEs
- readme: make English the main README
- make English the primary language of project docs

## 1.0.0 - 2026-11-05 22:40

First public release.

### Features

- Read local LINE data: `chats`, `read`, `unread`, `search`, `stats`, `members`, `contacts`, `find-file`, `status`
- View and download images and files: `preview`, `download`
- Send text, files, photos and videos with `send`; reply to a message with `--reply-to`
- Mention group members with `send --mention` and `send --mention-all`
- React to and unsend messages: `react`, `unsend`
- Follow new messages live: `watch`
- Install a skill for AI agents: `skill install`
- Check for new versions with `update`, and automatically once a day
- Remove line-cli and its data: `uninstall`
