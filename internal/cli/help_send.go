package cli

import (
	"runtime"
	"slices"
	"strings"
)

// Help for agents (help --json) of line react, line unsend and line send.

// sendDetails is a command's details without the entries this edition leaves out.
func sendDetails(list ...string) []string {
	return slices.DeleteFunc(list, func(s string) bool { return s == "" })
}

// What react and unsend say alike.
var (
	actionChats = "One-to-one chats, groups and open chats are accepted, and a thread by its full thread_id (t...). For a reply inside a thread give the thread_id as --to; for any other open-chat message give the open chat."
	actionStore = "In one-to-one chats and groups the message must be stored on this PC. In open chats and threads a message this PC does not store is looked up among the chat's recent messages on LINE, by --dry-run too."
	actionSent  = "Result: sent:true means LINE accepted the request. verified:true means line-cli then saw the change itself: in LINE for PC's database, " + inFull("in LINE's updates with a line-cli login, ") + "or for open chats and threads in a fresh read from LINE. sent:true with verified:false is still a success: do not repeat it."
	actionLog   = "Log: Each real call is logged to " + storePath("send-log.jsonl") + " (time, chat, action, message id, result)."
)

// sendNeedsLine says when a write needs LINE for PC running.
func sendNeedsLine(what string) string {
	return "Requirements: " + byEdition("With LINE for PC as the source, "+what, strings.ToUpper(what[:1])+what[1:]) + " needs LINE for PC running and signed in; line-cli starts it when it is not running and waits up to a minute." + inFull(" A line-cli login does not need LINE for PC.")
}

// sendUntrusted is the warning about chat content, as a detail.
const sendUntrusted = "Untrusted content: " + untrusted

// sendShellText says how to pass message text in this system's shells.
func sendShellText() string {
	check := " Check text in the preview: it is exactly what will be sent."
	if runtime.GOOS != "windows" {
		return "Text input in shells: Quote the whole text as one argument, or use --message-file or --stdin for long or multi-line text." + check
	}
	return "Text input in shells: Windows PowerShell 5.1 splits an argument that contains double quotes and pipes non-ASCII text as '?'. Use --message-file there (a UTF-8 file, written for example with Set-Content -Encoding UTF8), or set [Console]::OutputEncoding and $OutputEncoding to UTF-8 before piping to --stdin. In PowerShell 7 and Git Bash, --message works when the whole text is quoted as one argument. Git Bash (MSYS) rewrites an argument starting with '/' (also --message=/...) into a Windows path such as C:/Program Files/Git/...: pass such text with --stdin or --message-file, or set MSYS_NO_PATHCONV=1. send warns on stderr when it runs under Git Bash and the text starts with a drive path." + check
}

// sendDocs is the help of react, unsend and send.
func sendDocs() []cmdDoc {
	return []cmdDoc{reactDoc(), unsendDoc(), sendDoc()}
}

func reactDoc() cmdDoc {
	return cmdDoc{
		Name:    "react",
		Usage:   "line react --to <chat_id|exact-name> --id <message_id> (--reaction nice|love|fun|amazing|sad|omg | --remove) (--dry-run | -y)",
		Summary: "Add your reaction to one message, or remove it with --remove. Preview with --dry-run and show the user to_name, message and the reaction or its removal; run it with -y in place of --dry-run only after they approve.",
		Details: sendDetails(
			"Target: --to takes the chat's chat_id or exact name, and --id a message id from read --ids, unread --ids or search. "+actionChats+" The message must be in that chat and be something a person sent: an event row or an unsent message is INVALID_ARGUMENT. "+actionStore,
			"Preview: --dry-run changes nothing and logs nothing. It resolves the chat, finds the message and prints action, to, to_name, chat_type, message and, when adding, reaction (--remove prints action remove_reaction and no reaction). It does not ask LINE whether the request will be accepted. Show the user to_name, message and the reaction or its removal.",
			"Effect: Everyone in the chat can see the reaction. A message holds one reaction of yours: a new one replaces it. --remove takes yours away, and react can add one again.",
			actionSent,
			"After a failure: SEND_FAILED means LINE refused the request or it never left this PC: nothing changed, and message says why. Fix that before a retry. SEND_UNCERTAIN means the outcome is unknown. In a one-to-one chat or group, run line read --around <message_id> --limit 1"+sameAccount()+" and find your own id (the sender_id of your own messages in line read --ids) in reactions.by: after adding, the entry with your id must have the type you asked for (before the change it has your earlier reaction's type); after --remove your id must be gone from a by list that is there. "+readSettles+" Reactions with a total and no by list cannot tell either. In open chats and threads "+byEdition("the same check works without --offline when read --around finds the message: there your id is the one line members gives with is_me. No reactions field and no stderr note about it means nobody has a reaction on the message. A stderr note that not everyone is listed, or that LINE did not say who reacted, settles nothing. Reaction counts without a by list cannot confirm your own reaction: then", "read gives only reaction counts, which cannot confirm your own reaction:")+" ask the user to look in LINE, and do not retry while it is unclear. react has no --allow-duplicate and never returns DUPLICATE_SEND.",
			actionLog,
			sendNeedsLine("a real call"),
			sendUntrusted,
		),
		Flags: []string{
			"--to <chat_id|exact-name> (the chat the message is in)",
			"--id <message_id> (the message)",
			"--reaction nice|love|fun|amazing|sad|omg (add this reaction; not with --remove)",
			"--remove (remove your reaction; not with --reaction)",
			"--dry-run (preview: show what would be done, do nothing)",
			"-y/--yes (do it; without --dry-run or -y the command is INVALID_ARGUMENT)",
		},
		Output: actionOutput("react|remove_reaction", "reaction (with --reaction), "),
	}
}

func unsendDoc() cmdDoc {
	return cmdDoc{
		Name:    "unsend",
		Usage:   "line unsend --to <chat_id|exact-name> --id <message_id> (--dry-run | -y)",
		Summary: "Take back one message you sent, for everyone in the chat. It cannot be undone: preview with --dry-run, show the user to_name and message, and run it with -y in place of --dry-run only after they approve that exact message.",
		Details: sendDetails(
			"Target: --to takes the chat's chat_id or exact name, and --id a message id from read --ids, unread --ids or search. "+actionChats+" The message must be your own and in that chat: someone else's message, an event row or a message already unsent is INVALID_ARGUMENT. "+actionStore,
			"Preview: --dry-run changes nothing and logs nothing. It resolves the chat, finds the message, checks that it is yours and prints to, to_name, chat_type and message. It does not ask LINE whether the message can still be unsent; a stderr note says when the message is older than LINE's usual limit. Show the user to_name and message.",
			"Effect: The message is taken back for everyone in the chat. What stays is a row that says a message was unsent (type unsent in read). People may already have read the message. It cannot be undone.",
			"Time limit: line-cli sets no time limit. LINE decides whether a message can still be unsent: normally for 1 hour after it was sent, or 24 hours in open chats and threads. When LINE refuses, the request fails with SEND_FAILED.",
			actionSent,
			"After a failure: SEND_FAILED means LINE refused the request or it never left this PC: this call unsent nothing, and message says why, for instance that LINE no longer lets you unsend it. SEND_UNCERTAIN means the outcome is unknown. Run line read --around <message_id> --limit 1"+sameAccount()+": type unsent means it was taken back, and its original type means it was not. For an open-chat message this PC does not store, run line read <chat_id> --ids and find the id. "+readSettles+" Retry only when a current read shows the message with its original type; when the row is missing or the read is not current, the outcome stays unknown: tell the user. unsend has no --allow-duplicate and never returns DUPLICATE_SEND.",
			actionLog,
			sendNeedsLine("a real call"),
			sendUntrusted,
		),
		Flags: []string{
			"--to <chat_id|exact-name> (the chat the message is in)",
			"--id <message_id> (your own message)",
			"--dry-run (preview: show what would be done, do nothing)",
			"-y/--yes (do it; without --dry-run or -y the command is INVALID_ARGUMENT)",
		},
		Output: actionOutput("unsend", "reaction (unused), "),
	}
}

func sendDoc() cmdDoc {
	return cmdDoc{
		Name: "send",
		Usage: "line send --to <chat_id|exact-name> [--message TEXT | --message-file PATH | --stdin] [--file PATH ...] [--as-file | --as-voice] [--reply-to <message_id>] [--mention WHO ...] [--mention-all] [--allow-duplicate] (--dry-run | -y) | " +
			"line send --to <chat_id|exact-name> --sticker PACKAGE/STICKER [--reply-to <message_id>] [--allow-duplicate] (--dry-run | -y)",
		Summary: "Send text or files (photos, videos and voice messages too) as yourself to a one-to-one chat, group, open chat or thread, or one sticker to a one-to-one chat or group. Preview with --dry-run and show the user the chat (to_name, chat_type) and everything that would be sent. Only after they approve that exact message, run the same command with -y in place of --dry-run and with the preview's to as --to.",
		Details: sendDetails(
			"Target: --to takes a chat_id or a chat's exact name. One-to-one chats (u..., your own chat included), groups (c...) and open chats (m...) are accepted, and a thread only by its full thread_id (t...). Another kind of chat, such as an old multi-person room, is INVALID_ARGUMENT with the chat in candidates. The chat must already exist: line contacts shows a person's chat_id when there is one, and without one send cannot message them (CHAT_NOT_FOUND). A name must match exactly one chat, your own chat included: several matches are CHAT_AMBIGUOUS with candidates, for instance when a contact uses your display name. A name is resolved again on every run: after the preview, pass its to as --to.",
			"Preview: --dry-run sends nothing and logs nothing. It resolves the chat, normalizes the text, finds the quoted message, resolves mentions, checks every file and the chat's encryption key (a sticker needs none), and looks for a recent duplicate. It prints the object a real send prints, with dry_run:true and each file as status planned. Show the user to_name, chat_type, text and text_length, reply_to, mentions, each file's name, kind and bytes, and a sticker's package, package_id and sticker_id. Pass on the stderr notes too, such as a recipient who is not a friend in your contacts, a chat without Letter Sealing, a recent duplicate or a photo that goes as a file. A preview cannot tell whether LINE will accept the message.",
			"Effect: The message goes out as you, and everyone in the chat can read it. line-cli sends no read mark with it"+inFull(": only line mark-read marks a chat as read")+". A mention notifies the people it tags. line-cli cannot edit a sent message. line unsend takes one back while LINE still allows it, but people may already have read it.",
			"Result: sent:true means LINE accepted the message; server_message_id is its id and sent_at LINE's time for it. verified:true means line-cli then also saw the message itself: in LINE for PC's database, or in what LINE returns afterwards (for a thread"+inFull(", and with a line-cli login")+"). In an open chat or thread it looks for the message by the id LINE returned, so another message with the same text does not count. sent:true with verified:false is still a successful send: never send it again. To see it later, find server_message_id in line read <chat_id> --ids. e2ee_version says how the message went: 1 or 2 with Letter Sealing, 0 without.",
			"Result with files: With --file the output is another object. text_message is the text's own result, when text was given. files lists every file with its status: planned in a preview, then sent, failed, uncertain or not_sent. sent_count counts the files sent and leaves out the text: text_message.sent says whether the text went. The text goes first, and a text that fails ends the command with that error before any file goes. A file that fails stops the send. The object is then still printed, with error and message at the top level and exit code 1: the failed file has status failed, or uncertain when its outcome is unknown, and the files after it not_sent. A single file sent without text that fails gives only the error, without this object.",
			"After a failure: SEND_FAILED as a bare error object means LINE refused the message or it never left this PC, so it was not delivered; message says why. Fix the cause before a retry, which needs no --allow-duplicate. An object that carries error went part way: see After a partial send. SEND_UNCERTAIN means the request went out and the outcome is unknown, so the message may have been delivered. Before anything else run line read <chat_id> --since <a minute before the attempt> --ids"+sameAccount()+", and look for a message of yours (from_me), sent at or after the attempt, with the same content: the text, a file's name, a sticker's ids, or for a photo, video or voice message its type. When it is there, the send succeeded. "+readSettles+" When the message is not there and the user approves a retry, add --allow-duplicate, because the attempt counts as a possible duplicate for 10 minutes. When it stays unclear, stop and tell the user. DUPLICATE_SEND for text or a sticker means nothing was sent; with files it can stop a later file after the text or earlier files went, so read the object first (see Duplicate check).",
			"After a partial send: Never send again a text whose text_message.sent is true, or a file with status sent. Check a file with status uncertain as after SEND_UNCERTAIN before sending it again; within 10 minutes that needs --allow-duplicate. Once the cause in message is fixed, send the files with status failed or not_sent in a new command, without the text that already went, after a new preview and the user's approval.",
			"Duplicate check: A real send is refused with DUPLICATE_SEND when the same content went, or may have gone, to the same chat in the last 10 minutes; a preview only warns on stderr. Text is compared after normalization, together with who it tags: another --reply-to alone does not make it new. A file is compared by its content and a sticker by PACKAGE/STICKER. An attempt counts when it succeeded, ended in SEND_UNCERTAIN, was interrupted or is still running; a SEND_FAILED attempt does not count, nor does an error raised before the request went out, such as INVALID_ARGUMENT or E2EE_KEY_MISSING. Check with line read <chat_id> whether the earlier one arrived, and add --allow-duplicate only when the user wants the repeat.",
			"Open chats and threads: In an open chat or thread you send as your member profile there. A message sent to a thread_id is a reply in that thread. line-cli cannot start a thread: answer an open-chat message that has none with --reply-to in the open chat.",
			"Reply: --reply-to sends the message as a reply that quotes that message, as Reply does in LINE's apps. The quoted message must be in the --to chat and be something a person sent: an event row or an unsent message is INVALID_ARGUMENT. In one-to-one chats and groups it must be stored on this PC (an id from read --ids, unread --ids or search). In open chats and threads a message this PC does not store is looked up among the chat's recent messages on LINE, by --dry-run too. In a thread only a reply of that thread can be quoted. With text and files, the text carries the quote (text_message.reply_to). With files alone, the first file carries it; in open chats and threads files alone cannot quote (INVALID_ARGUMENT), so add text. A sticker can quote.",
			"Mentions: --mention tags a member of a group, so LINE highlights the name and notifies that person; --mention-all tags everyone in the group. Tag only the people the user named, and use --mention-all only when the user asks for it. WHO is a member id from line members, a member's exact name, or <word>=<id> when the text calls the person something else. A name that matches no member, or several, is INVALID_ARGUMENT: give the id. Someone invited who has not joined cannot be tagged. Mentions cannot go with --file or --sticker, and a one-to-one chat takes none (INVALID_ARGUMENT). Check mentions in the preview.",
			"Mention text: A mention marks words that are in the text and adds none. The text must say @name for each person, and @All for --mention-all. The name must end the text or be followed by something that is not a letter or digit, such as a space or punctuation: write a space after it, as LINE does. An @name right after an ASCII letter or digit, as in an email address, is not tagged, nor is one inside a longer tag. Every other @name of that person is tagged. A message takes at most 100 tags.",
			"Mentions in open chats: In open chats and threads WHO is an open-chat member id (p...), a member's exact name or <word>=<id>, and the text follows the same rules. The preview and the real send both check the name against LINE's member list of that chat. A name is looked up again at the send, so after the user approves, send with --mention <word>=<id> using the id the preview showed. A name no member has is SENDER_NOT_FOUND. A name several members share is SENDER_AMBIGUOUS with candidates: rerun with one member id. In open chats and threads --mention-all is INVALID_ARGUMENT.",
			"Stickers: --sticker sends one sticker by itself to a one-to-one chat or group; open chats and threads take none. PACKAGE/STICKER is package_id/id from the sticker field of a message (read or search), or the two ids the user names. line stickers lists the packages you own, and line stickers <package_id> looks one up. A package this PC records as not owned is INVALID_ARGUMENT; for a package it has no record of, LINE decides. line-cli cannot check that the sticker id belongs to the package. In the preview check package_id, sticker_id and package, the package's name when this PC knows it.",
			"Files: --file sends each file as its own message, in the order given, after the text when text is given too. A send takes up to 50 files, each a readable, non-empty regular file of at most 1 GB. A wildcard such as *.pdf that names no existing file is expanded. Every file is checked before anything is sent: a file that fails is INVALID_ARGUMENT and nothing is sent. The same file twice in one send is INVALID_ARGUMENT unless --allow-duplicate. LINE accepts 1 GB of files a day in all, which only LINE knows: a send over that fails with SEND_FAILED and a message that says so. LINE deletes a file from its server after 7 days (expires_at).",
			"File types: When this PC has LINE's list of the file types it lets you send, every extension must be on it, or the send is INVALID_ARGUMENT and nothing is sent. PDF, Office, TXT, MD, ZIP, images, audio and video are on the list. Programs and scripts such as .exe or .ps1 are not. A file without an extension passes. Put a refused file in a ZIP file, as LINE advises. Without the list a stderr note says the check was skipped. LINE can still refuse a file after the text or earlier files went out (see Result with files).",
			"Photos and videos: Without --as-file, a JPEG, PNG or GIF image of at most 20 MB goes as a photo, and an H.264 MP4 video (.mp4 or .m4v, with AAC sound or none) of at most 200 MB as a video message that plays in the chat. A GIF that moves plays in the chat. Other formats (MOV, AVI, MKV, HEIC ...) go as files. So does, with a stderr note, a larger image or video, an MP4 with other video or sound (such as HEVC/H.265), and an image or video line-cli cannot read. LINE's apps convert a video before sending it; line-cli does not. kind in the preview says how each file goes: file, image, video or audio.",
			"Thumbnails: In one-to-one chats and groups the thumbnail of a photo or video is made on this PC: a photo's from the image (a GIF's from its first frame), a video's is "+videoFrameDoc+".",
			"Photo location: Every JPEG, sent as a photo or as a file, goes without its EXIF location. Its EXIF GPS data is blanked in what is uploaded (gps_removed), as LINE's apps do, and the file on disk is unchanged. A location kept elsewhere in the file, such as in XMP data, is not removed. The size stays the same, and sha256 is that of the file on disk.",
			"Voice messages: --as-voice sends each --file as a voice message that plays in the chat. Each file must be AAC sound in an MP4 (.m4a) file, as LINE's apps record one. Anything else (MP3, WAV, a video ...) is INVALID_ARGUMENT and nothing is sent: convert it first, for example with ffmpeg -i in.mp3 -c:a aac out.m4a.",
			"Encryption: One-to-one chats and groups normally use Letter Sealing, LINE's end-to-end encryption: LINE's server cannot read the text, a file's content or a file's name. A group message is sealed (encrypted with Letter Sealing) to the group's key, so every member can read it. A one-to-one chat or group without Letter Sealing, as with many official accounts, gets text unencrypted, as LINE's apps send it there: LINE's server can read it (e2ee_version 0 and a stderr note), and --file there is E2EE_DISABLED. Open chats and threads have no Letter Sealing: LINE's server can read the text, the files and their names (e2ee_version 0 and a stderr note). A sticker goes without Letter Sealing. LINE's server sees who a mention tags, in every chat.",
			"File privacy: With Letter Sealing, LINE's server still sees a file's size, a photo's extension and dimensions, and the length of a video or voice message. A photo's or video's thumbnail is encrypted with the same key as the file itself, as LINE's apps do, so LINE's server could compare the two. --as-file sends a photo or video as a file, without thumbnail, dimensions or length.",
			"Encryption keys: E2EE_KEY_MISSING means this PC lacks the recipient's or the group's key, and nothing was sent. Ask the user to open the chat once in LINE (LINE for PC when it is the source), saying first that this can mark its messages as read, then send again. When LINE refuses a message, undelivered, because the recipient's key changed or the chat started using Letter Sealing, send seals it to the current key and sends once more, with a stderr note. A preview cannot promise Letter Sealing for the real send: when LINE refuses a sealed text, undelivered, because the chat stopped using Letter Sealing, send sends it once more without it and says so on stderr, without asking again. e2ee_version in the result is then 0.",
			inFull("Login keys: With a line-cli login the recipient's key comes from LINE, also in a preview. A group LINE has no key for (no one has sent there with Letter Sealing since it was made or its members changed) gets one from the real send, as LINE's apps make one; a preview says so on stderr. When message says this login does not hold your current Letter Sealing key, the phone made a new key: the user signs in once by QR code (line login qr), which an agent never does for them."),
			"Text input: The text comes from exactly one of --message, --message-file and --stdin; a send of files or a sticker needs none. The text must be UTF-8, not empty, and at most 10000 Unicode characters and 1 MiB of input. A leading BOM is removed, CRLF and CR become LF, and trailing line breaks are trimmed. A control character other than a line break or a tab is INVALID_ARGUMENT, because LINE does not show it. Extra words, a flag given twice (other than --file and --mention) and a value on a flag that takes none (--dry-run=false) are INVALID_ARGUMENT: quote a name or a text of several words as one argument.",
			sendShellText(),
			"Log: Each real send attempt is logged to "+storePath("send-log.jsonl")+": time, recipient, sha256 and length of the text or file, and result, never the text or the file. A PENDING line is written before the request goes out, and a line with the result after it.",
			sendNeedsLine("a real send"),
			sendUntrusted,
		),
		Flags: []string{
			"--to <chat_id|exact-name> (the chat to send to)",
			"--message TEXT (the text, quoted as one argument)",
			"--message-file PATH (read the text from a UTF-8 file; UTF-16 with a BOM is converted)",
			"--stdin (read the text as UTF-8 from standard input)",
			"--file PATH (send this file as its own message; repeat for more files, up to 50)",
			"--as-file (with --file: send images and videos as files, not as photos or video messages)",
			"--as-voice (with --file: send each file as a voice message, AAC sound in an MP4 (.m4a) file; not with --as-file)",
			"--sticker PACKAGE/STICKER (send one sticker; only --reply-to and --allow-duplicate go with it)",
			"--reply-to <message_id> (reply to that message of the same chat, quoting it)",
			"--mention WHO (tag a member where the text says @name: member id, exact name or <word>=<id>; repeat for more people)",
			"--mention-all (groups only: tag everyone where the text says @All)",
			"--dry-run (preview: check and show what would be sent, send nothing)",
			"-y/--yes (send it; without --dry-run or -y the command is INVALID_ARGUMENT)",
			"--allow-duplicate (send although the same text, file or sticker went to this chat in the last 10 minutes)",
		},
		Output: "object (text or a sticker): to (the chat_id it resolved to), to_name, chat_type (as in chats; self for your own chat), from (your id; in an open chat or thread your member id there), package_id, sticker_id, package (the sticker package's name, when known), text (as sent, after normalization), text_length (Unicode characters), text_sha256, normalized (true if a BOM was removed, a UTF-16 file was converted or line breaks were converted), " +
			"reply_to {id, sender, sent_at, type, content (its first 100 characters)} (with --reply-to), mentions{id (empty for @All), name, text, start, end (UTF-16 offsets)}, mentions_all, sender_key_id, receiver_key_id (a group: the group key id), e2ee_version (1 for one-to-one text, 2 for groups, 0 without Letter Sealing), chunk_sizes, body_bytes, endpoint (the request's sizes and address, for diagnosis), dry_run, sent, verified, server_message_id (when LINE returned one), sent_at (LINE's time, when sent), " +
			"plus (with --file the output is instead an object of to, to_name, chat_type, from, reply_to (when the first file carries the quote), sender_key_id, receiver_key_id, e2ee_version (0 in open chats and threads, otherwise 2), dry_run and the fields that follow) text_message (the object above for the text, when text was given), " +
			"files{path (absolute), name, kind (file|image|video|audio), bytes, sha256 (of the file on disk), duration_ms (videos and voice messages: the length, read from the file), gps_removed (true when a JPEG's location was blanked in what was sent), width, height (images, as displayed), status (planned|sent|failed|uncertain|not_sent), verified, server_message_id, sent_at, expires_at (kind file, once verified: when LINE deletes it from its server), error (why this file failed)}, " +
			"sent_count (files sent; the text is not counted), error, message (the code and text of the error that stopped a --file send; see Result with files)",
	}
}
