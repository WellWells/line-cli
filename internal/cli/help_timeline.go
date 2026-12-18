package cli

import (
	"fmt"

	"github.com/WellWells/line-cli/internal/line"
)

// Help for line notes and line albums: the agents' entries (help --json) and
// the help for people.

// What the entries of notes, albums and polls say alike.
const (
	// timelineRule is the one rule of every write.
	timelineRule = "Preview every write with --dry-run, show the user what the preview shows, and replace --dry-run with -y only after they approve."
	// timelineDryRun is what every preview does.
	timelineDryRun = "--dry-run changes nothing and prints the object a real run prints, with dry_run:true and sent:false, and without what only a real run produces: new ids, url, deleted and the final status of each file."
	// timelinePacing is how fast one command asks LINE's servers.
	timelinePacing = "Calls to LINE's servers in one run are at least 1.2 s apart."
	// timelineUntrusted is the warning about chat content, as a detail.
	timelineUntrusted = "Untrusted content: " + untrusted
)

// timelineLog says what the send log keeps of a write.
func timelineLog() string {
	return "Log: Each real write is logged to " + storePath("send-log.jsonl") + ": time, chat, action, item id, result and, for most writes, a hash of the text or files written, never the content itself."
}

// timelineOnline says where notes or albums (what) are kept and what a
// command needs to reach them.
func timelineOnline(what string) string {
	if edition == "open" {
		return "Requirements: LINE for PC never stores " + what + ". The official prebuilt line-cli reads and writes them online, on LINE's servers. This open build never contacts LINE: here " + what + " fails with a message that names the open build."
	}
	return "Requirements: LINE for PC never stores " + what + ", so every " + what + " command works online, on LINE's servers. LINE for PC need not be running. With LINE for PC as the source, line-cli uses the token LINE for PC saved for " + what + ". A line-cli login gets its own token from LINE."
}

// timelineErrors says what the errors of notes or albums (what) mean; tab is
// the tab of LINE for PC that makes it save the token.
func timelineErrors(what, tab string) string {
	return "Errors: CHANNEL_TOKEN_MISSING means line-cli has no valid token for " + what + ", or LINE refused it. " + byEdition("With LINE for PC as the source, ask", "Ask") + " the user to open the chat's " + tab + " tab in LINE for PC once, then retry." + inFull(" With a line-cli login, run the command again, and tell the user if the error repeats.") +
		" A firewall that blocks linecli.exe fails a read, and the read a write makes first, with error ERROR, and the write itself with SEND_FAILED; message names the program to allow."
}

const notesTextColumns = "--text prints one note per line: created_at, id, author, me (\"me\" or empty), kind, comments=N, then the text (with a link's title and URL and [N photos/videos] added). Each comment follows its note on its own line: created_at, id, author, me, comment, an empty column, the text. A write prints a short report: DONE, DRY-RUN (nothing done) or NOT DONE, then the action, the chats and the ids. " + textEscapes

const albumsTextColumns = "--text prints one album per line: id, title, photos=N, created_at, updated_at. With --id it prints one photo per line: created_at, id, uploader, me, type, WIDTHxHEIGHT. download prints download's --text columns. A write prints a short report: DONE, DRY-RUN (nothing done) or NOT DONE, then the action, the group, the album, each file with its status and the deleted count. " + textEscapes

// timelinePlanFields are the fields of a notes or albums write.
const timelinePlanFields = "(writes print one object of) action (notes: note_add|note_comment|note_edit|note_delete|comment_delete; albums: album_create|album_add|album_delete|photo_delete), to, to_name, chat_type, text (the note or comment; for a delete, the first 100 characters of what is deleted), previous (note_edit: the note's text before the edit), post_id, comment_id, album_id, title (the album's title; after add --title with --allow-duplicate, the title LINE gave), photo_count (album_delete: how many photos the album holds), " +
	"files{name, kind, bytes, gps_removed (a JPEG's EXIF location was blanked in what was sent), status (planned|sent|failed|uncertain|not_sent: failed was certainly not added, uncertain may have been added so check before adding it again, not_sent was not tried), error}, photos (photo_delete: the photo ids), url (a note's https://line.me link, or an album's line:// link that only LINE's app opens), dry_run, sent, " +
	"deleted (photo_delete: how many of the requested photos are gone when line-cli reads the album again, 0 included; absent when that read failed; sent:true alone does not confirm that every photo was deleted), error, message (only when a write went part way: an album was made or some photos were added but a later step failed, or fewer photos were deleted than asked; the command then exits 1)"

// timelineDownloadFields are download's fields, which notes download and
// albums download print.
const timelineDownloadFields = "(download prints download's array of) id, chat_id, chat_name, type, sender, sender_id, filename, sent_at (the photo's upload time), from_me, status, saved_as, bytes, note"

func notesDoc() cmdDoc {
	return cmdDoc{
		Name: "notes",
		Usage: "line notes <chat_id|name> [--limit N] [--comments N] [--since T] [--until T] [--cursor C] | line notes <chat_id|name> --search TEXT [--limit N] [--comments N] | line notes <chat_id|name> --id POSTID [--comments N] | line notes download <chat_id|name> --id POSTID | " +
			"line notes add --to <chat_id|exact-name> (--message S | --message-file PATH | --stdin) (--dry-run | -y) [--allow-duplicate] | " +
			"line notes comment --to <chat_id|exact-name> --id POSTID (--message S | --message-file PATH | --stdin) (--dry-run | -y) [--allow-duplicate] | " +
			"line notes edit --to <chat_id|exact-name> --id POSTID (--message S | --message-file PATH | --stdin) (--dry-run | -y) [--allow-duplicate] | " +
			"line notes share --from <chat_id|exact-name> --id POSTID --to <chat_id|exact-name> (--dry-run | -y) [--allow-duplicate] | " +
			"line notes delete --to <chat_id|exact-name> --id POSTID [--comment COMMENTID] (--dry-run | -y)",
		Summary: "Read, search and download the notes (記事本, also called 備忘錄) of a group or of a one-to-one chat with a friend; add a text note, comment on a note, edit your own text note, share a note to another chat, or delete your own note or comment. " + timelineRule,
		Details: []string{
			"Target: Notes work in groups (chat_id c...) and in one-to-one chats with friends. An open chat, a thread, an official account, a multi-person chat or your own chat is INVALID_ARGUMENT. A read takes <chat_id|name>, resolved as read resolves it. A write takes --to with the whole chat_id or the exact chat name; with -y, give the chat_id the preview printed in to and the same note and comment ids. share takes the note's chat in --from and one receiving chat in --to, both exact. A first argument add, comment, edit, share, delete or download is the subcommand, so name a chat called like one of them by its chat_id. Note ids and comment ids come from notes output.",
			"Preview: " + timelineDryRun + " It resolves the chat and checks the form of the ids; add, comment and edit also check the text and look for a recent duplicate. Every preview needs the chat's notes token, so it can fail with CHANNEL_TOKEN_MISSING. comment does not read the note: read it with line notes <chat_id> --id POSTID before asking for approval. edit reads the note and prints its current text in previous. share reads the note in --from and prints author, text and to_name: show the user all three, since the note may not be theirs. delete reads the note or the comment, refuses one that is not yours and prints its first 100 characters in text. No preview shows whether LINE will accept the write. Show the user the chat, the action and the text or the item to delete.",
			"Effect: Everyone in the chat can read a new note, and LINE posts a notice of it in the chat. Everyone who opens the note sees a comment or an edit. share puts a card of the note in the receiving chat; LINE decides who can open the original note, and sharing grants no access. delete without --comment removes the whole note, and with --comment only that comment; line-cli cannot undo either. Undo an add by deleting the note, a comment by deleting it with --comment, and an edit by editing again with the text in previous. notes cannot take back a shared card.",
			"Result: A real write prints sent:true. add prints post_id and url, comment prints comment_id, edit prints previous (the text it replaced), delete prints text (the first 100 characters of what it deleted) and share prints from, to, author and the note's whole text. A notes write has no partial result: it prints this object, or an error object with exit 1.",
			"After a failure: SEND_FAILED means the write did not happen, and message says why. After SEND_UNCERTAIN check before any retry" + sameAccount() + ": line notes <chat_id> for add (a new note of yours, from_me, with that text) and for a deleted note (gone from a list that reaches back past its created_at; raise --limit until it does). line notes <chat_id> --id POSTID --comments 500 for a comment (a new comment of yours with that text), an edit (the note's text is the new text) and a deleted comment (its id is gone from a list that reaches back to it; a comment older than the newest 500 cannot be checked). line read <chat_id> --since <a minute before the attempt> on the receiving chat for share (a card of yours for that note, sent at or after the attempt). " + readSettles + " If the change is there, do not repeat it. If a check that covers it shows that it is not, preview again and get approval. If it stays unclear, stop and tell the user. DUPLICATE_SEND refuses an add, comment, edit or share that succeeded or may have happened (uncertain, interrupted or still running) in the last 10 minutes: the same text to the same chat or note, or the same note to the same receiving chat. A preview only warns of it on stderr. An approved repeat needs --allow-duplicate. delete has no duplicate check and does not accept the flag.",
			fmt.Sprintf("List: notes <chat> prints the most recently created notes first (default %d, max %d). An edited note keeps its place by created_at. --since and --until select by created_at. When the list is full, a stderr note gives the --until value for the next older page; notes created in that second come again, so drop ids already seen. A run reads at most %d pages of notes; when it stops there, a stderr note gives a --cursor that continues the scan, to use with the same --since and --until. --comments N adds each note's newest N comments, oldest first.", line.DefaultNotesLimit, line.MaxNotesLimit, 25),
			"Search: --search TEXT prints the chat's notes whose text has TEXT, in LINE's own order. LINE needs a few minutes before it finds a new note. --search works with --limit and --comments only: --id, --since, --until or --cursor with it is INVALID_ARGUMENT.",
			fmt.Sprintf("One note: notes <chat> --id POSTID prints one note object with its newest comments, oldest first (default %d, max %d, --comments 0 for none). A stderr note says when the note has more comments than printed. --limit, --since, --until or --cursor with --id is INVALID_ARGUMENT.", line.DefaultNoteComments, line.MaxNoteComments),
			"Download: notes download <chat> --id POSTID saves the note's photos and videos into " + storePath("downloads") + ", named and reused as download does, and prints download's array with a status for each file.",
			"Kinds: kind is note (text), link (a link preview, in link) or poll. A poll is an old poll posted as a note: its question is the text, and its options and votes are not read, so never guess them." + inFull(" Polls from the chat menu are read with line polls."),
			"Edit: edit replaces the text of your own text note and keeps its style. Someone else's note, a note with photos, videos, stickers or other content, a poll, or text equal to the current text is INVALID_ARGUMENT, also with --dry-run.",
			"Delete: You can delete only your own notes and comments. Someone else's note or comment, or a --comment id the note does not have, is INVALID_ARGUMENT, also with --dry-run.",
			"One-to-one chats: A chat with a friend has no notes until someone adds the first one. Until then the list and --search print [], and --id, download, comment, edit, share and delete are INVALID_ARGUMENT. Reading never creates the notes; only a real add does.",
			"Text input: add, comment and edit take the text from exactly one of --message, --message-file and --stdin. The text must be valid UTF-8 of at most 10000 characters. A leading BOM is removed, CRLF and CR become LF, and trailing line breaks are trimmed. Empty text, or a control character other than a line break or a tab, is INVALID_ARGUMENT. Check text in the preview: it is exactly what will be written.",
			"Not supported: notes in open chats, notes with yourself, likes, and creating a note with photos, which LINE refuses from a desktop client." + inFull(" Polls are made with line polls."),
			timelineOnline("notes"),
			timelineErrors("notes", "Notes (記事本)"),
			fmt.Sprintf("Limits: A run reads at most %d pages of one note's comments. ", 25) + timelinePacing,
			timelineLog(),
			"Text output: " + notesTextColumns,
			timelineUntrusted,
		},
		Flags: []string{
			fmt.Sprintf("--limit N (list, --search: how many notes; default %d, max %d)", line.DefaultNotesLimit, line.MaxNotesLimit),
			fmt.Sprintf("--comments N (list, --search: each note's newest N comments inline, default 0, max %d; with --id: default %d, max %d, 0 for none)", line.MaxNoteInlineComments, line.DefaultNoteComments, line.MaxNoteComments),
			"--since T (list: notes created from T on)",
			"--until T (list: notes created up to T)",
			"--cursor C (list: continue the scan where a run that read its page limit stopped; C comes from that run's stderr note)",
			"--search TEXT (the notes whose text has TEXT; at least 2 characters)",
			"--id POSTID (one note; download, comment, edit, share and delete need it)",
			"--from <chat_id|exact-name> (share: the chat that holds the note)",
			"--to <chat_id|exact-name> (writes: the chat to write in; share: the one receiving chat)",
			"--message S (add, comment, edit: the text)",
			"--message-file PATH (add, comment, edit: the text from a UTF-8 file; safest on Windows PowerShell 5.1)",
			"--stdin (add, comment, edit: read the text from standard input)",
			"--comment COMMENTID (delete: delete this comment of the note, not the note)",
			"--dry-run (writes: preview, change nothing)",
			"-y/--yes (writes: do it, only after the user approved the preview)",
			"--allow-duplicate (add, comment, edit, share: allow an intended repeat within 10 minutes)",
		},
		Output: "array of notes (most recently created first, or LINE's order with --search; with --id one note object): id, chat_id, chat_name, author (the name you know them by, else the name LINE gives), author_id (only with --ids or where two people share a name), from_me (only when true: your own note), text, kind (note|link|poll), created_at, updated_at (only when it differs), comment_count, like_count, media{id, type (image|video)}, link{title, url}, url (the note's line.me link), " +
			"comments[] of: id, author, author_id, text, created_at, from_me (only when true; comments oldest first), " + timelineDownloadFields + ", " + timelinePlanFields + ", (share prints one object of) action (note_share), from, from_name, to, to_name, chat_type, post_id, author, text (the note's whole text), dry_run, sent",
	}
}

func albumsDoc() cmdDoc {
	return cmdDoc{
		Name: "albums",
		Usage: "line albums <chat_id|name> [--id ALBUMID [--limit N]] | line albums download <chat_id|name> --id ALBUMID [--photo PHOTOID ... | --limit N] | " +
			"line albums add --to <chat_id|exact-name> (--title T [--file PATH ...] | --id ALBUMID --file PATH [--file PATH ...]) (--dry-run | -y) [--allow-duplicate] | " +
			"line albums delete --to <chat_id|exact-name> --id ALBUMID [--photo PHOTOID ...] (--dry-run | -y)",
		Summary: "List a group's albums (相簿) and their photos, download photos, make an album, add photos, or delete an album or some of its photos. " + timelineRule,
		Details: []string{
			"Target: Groups only (chat_id c...); any other chat is INVALID_ARGUMENT. A read takes <chat_id|name>, resolved as read resolves it. A write takes --to with the group's whole chat_id or exact name; with -y, give the chat_id the preview printed in to and the same album and photo ids. A first argument add, delete or download is the subcommand, so name a group called like one of them by its chat_id. Album ids come from albums <chat>, and photo ids from albums <chat> --id ALBUMID.",
			fmt.Sprintf("Preview: "+timelineDryRun+" An add preview checks every file and the form of the title or of the album id, and lists each file with status planned. It does not check that the album exists or that the title is free, so list the group's albums first. A delete preview reads the album, refuses an unknown album id and prints title and photo_count: show the user both. A delete --photo preview reads the album's newest %[1]d photos, refuses a photo id that is not among them or is given twice, and prints only the ids in photos, so look at them with albums <chat> --id ALBUMID --limit %[1]d first. Show the user the group, the action and the files or what will be deleted.", line.MaxAlbumPhotosLimit),
			"Effect: Everyone in the group sees a new album and added photos, and LINE posts a notice of a new album in the chat. A JPEG is added without its EXIF location, as LINE's apps send it; a location kept elsewhere in the file, such as in XMP data, stays. Deleting an album removes it and everything in it for the whole group, including what was added after the preview. Deleting with --photo removes only those photos. line-cli cannot undo a deletion. LINE decides who may delete and refuses the others with SEND_FAILED. Undo an add by deleting the new album, or by deleting the added photos with --photo.",
			"Result: A real write prints sent:true. add prints album_id, url and, when photos were given, files, each with status sent, and for a new album its title. When an album was made or some photos were added but a later step failed, the object is still printed, with error and message at the top level and a status for every file: sent, failed, uncertain or not_sent. The command then exits 1, and with --out the file is still written. An add --id that adds nothing prints only an error object. delete --photo prints deleted, the count of the requested photos that are gone; fewer than asked is error SEND_FAILED with sent:true and exit 1. deleted is absent when line-cli could not read the album again: check with albums <chat> --id ALBUMID --limit 1000.",
			"After a failure: SEND_FAILED in an error object without sent means nothing was done. After SEND_UNCERTAIN, or a file with status uncertain, check before any retry" + sameAccount() + ": line albums <chat_id> for a new or deleted album, and line albums <chat_id> --id ALBUMID --limit 1000 for its photos (the default lists only the newest 100, so a photo missing from a shorter list proves nothing). The list gives no file names: tell photos apart by count and created time, and download them when that does not settle it. Never redo what was sent, and add again only what a list that covers it shows is missing. When a partial add printed album_id, keep that album: add only the missing photos with albums add --id ALBUMID, without --title. DUPLICATE_SEND refuses an add that succeeded or may have happened (uncertain, interrupted or still running) in the last 10 minutes: the same title in the same group, or the same set of photos, by content in any order, to the same album. A preview only warns of it on stderr. An approved repeat needs --allow-duplicate. delete has no duplicate check and does not accept the flag.",
			fmt.Sprintf("Add: add --title T makes a new album and adds the --file photos to it; --file is optional there. add --id ALBUMID adds photos to an existing album and needs --file. Photos are JPEG or PNG files of at most 20 MB, at most %d a run. Every file is checked before anything is sent: a missing, empty or oversized file, one that is not the image its extension says, or, without --allow-duplicate, the same photo twice is INVALID_ARGUMENT. Photos are uploaded in order, and the uploaded ones are then added to the album in one last step. After one upload fails, the later ones are not tried and the ones before it are still added. That last step can fail or stay uncertain too: files[].status says what is known of each photo, and adding to an existing album can then print only an error.", line.MaxAlbumUploadFiles),
			fmt.Sprintf("List: albums <chat> prints the group's albums with their photo counts. albums <chat> --id ALBUMID prints that album's photos and videos, newest first (default %d, max %d).", line.DefaultAlbumPhotosLimit, line.MaxAlbumPhotosLimit),
			"Download: albums download <chat> --id ALBUMID saves the album's newest --limit photos and videos, or those named with --photo, into " + storePath("downloads") + fmt.Sprintf(", named and reused as download does, and prints download's array with a status for each file. A --photo id that is not among the album's newest %d photos is INVALID_ARGUMENT.", line.MaxAlbumPhotosLimit),
			"Not supported: adding videos, renaming an album, and albums in one-to-one chats or open chats.",
			timelineOnline("albums"),
			timelineErrors("albums", "Albums (相簿)"),
			fmt.Sprintf("Limits: A run reads at most %d pages of albums or of photos; a stderr note says when it stops there. ", 20) + timelinePacing,
			timelineLog(),
			"Text output: " + albumsTextColumns,
			timelineUntrusted,
		},
		Flags: []string{
			"--id ALBUMID (list: print this album's photos; download, delete, add: the album)",
			fmt.Sprintf("--limit N (with --id, and for download: how many photos, newest first; default %d, max %d)", line.DefaultAlbumPhotosLimit, line.MaxAlbumPhotosLimit),
			"--photo PHOTOID (download, delete: only this photo of the album; repeat for more; not with --limit)",
			"--to <chat_id|exact-name> (add, delete: the group)",
			"--title T (add: make a new album with this title, one line of at most 100 characters; not with --id)",
			fmt.Sprintf("--file PATH (add: a JPEG or PNG photo of at most 20 MB; repeat for more, up to %d; wildcards such as *.jpg work)", line.MaxAlbumUploadFiles),
			"--dry-run (writes: preview, change nothing)",
			"-y/--yes (writes: do it, only after the user approved the preview)",
			"--allow-duplicate (add, for an intended repeat: make the album even if the group has one with this title, which LINE otherwise refuses, and title is then the one LINE gave it; add the same set of photos to the same album again within 10 minutes; or give the same photo twice in one run)",
		},
		Output: "array of albums: id, title, photo_count, image_count, video_count, created_at, updated_at, url (the album's line:// link, which only LINE's app opens), " +
			"(with --id an array of photos, newest first, of) id, type (image|video), uploader, uploader_id (only with --ids or where two people share a name), created_at, shot_at, width, height, from_me (only when true), " +
			timelineDownloadFields + ", " + timelinePlanFields,
	}
}

func notesHuman() humanCmd {
	text := "(--message TEXT | --message-file FILE | --stdin) (--dry-run | -y) [--allow-duplicate]"
	return humanCmd{name: "notes", group: groupNotes, args: "<chat>",
		short: [2]string{"List or search notes (preview changes and shares with --dry-run, then confirm with -y)", "列出或搜尋記事本（變更或分享前先用 --dry-run 預覽，確認後改用 -y）"},
		usage: []string{
			"notes <chat> [--limit N] [--comments N] [--since TIME] [--until TIME] [--cursor C]",
			"notes <chat> --search TEXT [--limit N] [--comments N]",
			"notes <chat> --id <id> [--comments N]",
			"notes download <chat> --id <id>",
			"notes add --to <chat_id> " + text,
			"notes comment --to <chat_id> --id <id> " + text,
			"notes edit --to <chat_id> --id <id> " + text,
			"notes share --from <chat_id> --id <id> --to <chat_id> (--dry-run | -y) [--allow-duplicate]",
			"notes delete --to <chat_id> --id <id> [--comment <id>] (--dry-run | -y)",
		},
		long: [2]string{"Read, search or download the notes of a group or of a one-to-one chat with a friend. Add a text note, comment, edit your own text note, share a note to another chat, or delete your own note or comment. Preview every change with --dry-run and check the chat and the text before -y; for a share, also check the author and the receiving chat. A deletion cannot be undone. LINE for PC does not store notes, so every command goes online; LINE need not be running. Open chats, notes with yourself and new notes with photos are not supported." + inFull(" For polls, use line polls."),
			"讀取、搜尋或下載群組與好友一對一聊天室的記事本。也能新增文字記事、留言、修改自己的文字記事、把記事分享到另一個聊天室，或刪除自己的記事或留言。每項變更都先用 --dry-run 預覽，確認聊天室和內容後改用 -y；分享時還要確認作者和接收的聊天室。刪除後無法復原。LINE 電腦版不會保存記事本，所以每次都會連網，LINE 不必開著。不支援社群和自己的聊天室，也不能建立附照片的記事。" + inFull("投票請用 line polls。")},
		flags: []humanFlag{
			humanLimit([2]string{"notes", "則記事"}, line.DefaultNotesLimit),
			{"--comments N", [2]string{"Also show each note's newest N comments", "每則記事一併列出最新 N 則留言"}},
			{"--since TIME", [2]string{"Notes created from this time", "從這個時間之後建立的記事"}},
			{"--until TIME", [2]string{"Notes created up to this time", "到這個時間為止建立的記事"}},
			{"--cursor C", [2]string{"Continue where a run that read its page limit stopped", "從上次讀到頁數上限的地方繼續讀"}},
			{"--search TEXT", [2]string{"Search this chat's notes, without --id or date and cursor filters", "搜尋這個聊天室的記事，不能搭配 --id、日期或游標"}},
			{"--id <id>", [2]string{"One note (id from the list)", "指定一則記事（id 來自列表）"}},
			{"--from <chat_id>", [2]string{"Share: the chat that holds the note (id or exact name)", "分享時，記事所在的聊天室（ID 或完整名稱）"}},
			{"--to <chat_id>", [2]string{"Chat to write in or to share to (id or exact name)", "要寫入或接收分享的聊天室（ID 或完整名稱）"}},
			{"--message TEXT", [2]string{"The text", "文字內容"}},
			{"--message-file FILE", [2]string{"Read the text from a UTF-8 file", "從 UTF-8 檔案讀取文字"}},
			{"--stdin", [2]string{"Read the text from standard input", "從標準輸入讀取文字"}},
			{"--comment <id>", [2]string{"Delete this comment of the note instead", "改為刪除這則記事的這則留言"}},
			{"--dry-run", [2]string{"Preview without changing anything", "預覽，不做任何變更"}},
			{"-y, --yes", [2]string{"Confirm the change", "確認執行"}},
			{"--allow-duplicate", [2]string{"Allow the same add, comment, edit or share again within 10 minutes", "允許 10 分鐘內重複同樣的新增、留言、修改或分享"}},
		}}
}

func albumsHuman() humanCmd {
	return humanCmd{name: "albums", group: groupNotes, args: "<chat>",
		short: [2]string{"List group albums and download photos (preview changes with --dry-run, then confirm with -y)", "列出群組相簿或下載照片（變更前先用 --dry-run 預覽，確認後改用 -y）"},
		usage: []string{
			"albums <chat> [--id <id> [--limit N]]",
			"albums download <chat> --id <id> [--photo <id> ... | --limit N]",
			"albums add --to <chat_id> (--title TITLE [--file PATH ...] | --id <id> --file PATH [--file PATH ...]) (--dry-run | -y) [--allow-duplicate]",
			"albums delete --to <chat_id> --id <id> [--photo <id> ...] (--dry-run | -y)",
		},
		long: [2]string{"List a group's albums and their photos, download photos, make an album, add JPEG or PNG photos, or delete an album or some of its photos. Groups only. Preview every change with --dry-run and confirm with -y. Deleting an album removes all its photos for the whole group and cannot be undone. LINE for PC does not store albums, so every command goes online; LINE need not be running.",
			"列出群組的相簿與照片、下載照片、建立相簿、加入 JPEG 或 PNG 照片，或刪除相簿或其中幾張照片。只限群組。每項變更都先用 --dry-run 預覽，確認後改用 -y。刪除相簿會讓整個群組失去裡面所有照片，無法復原。LINE 電腦版不會保存相簿，所以每次都會連網，LINE 不必開著。"},
		flags: []humanFlag{
			{"--id <id>", [2]string{"One album (id from the list)", "指定一本相簿（id 來自列表）"}},
			humanLimit([2]string{"photos", "張"}, line.DefaultAlbumPhotosLimit),
			{"--photo <id>", [2]string{"Only this photo; repeat for more", "只處理這張照片；要多張就重複指定"}},
			{"--to <chat_id>", [2]string{"The group to write in (id or exact name)", "要寫入的群組（ID 或完整名稱）"}},
			{"--title TITLE", [2]string{"Make a new album with this title", "用這個名稱建立新相簿"}},
			{"--file PATH", [2]string{fmt.Sprintf("A JPEG or PNG photo to add, at most 20 MB; repeat for more (up to %d)", line.MaxAlbumUploadFiles), fmt.Sprintf("要加入的 JPEG 或 PNG 照片，每張上限 20 MB；要多張就重複指定（最多 %d 張）", line.MaxAlbumUploadFiles)}},
			{"--dry-run", [2]string{"Preview without changing anything", "預覽，不做任何變更"}},
			{"-y, --yes", [2]string{"Confirm the change", "確認執行"}},
			{"--allow-duplicate", [2]string{"Even if the group has an album with this title, the same photos were just added, or a photo is given twice", "群組已有同名相簿、剛加過同樣的照片，或同一張照片給了兩次時，仍然執行"}},
		}}
}
