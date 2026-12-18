package cli

// What the help says differently on each system: Windows here, macOS in
// platform_unix.go. The rest of the help is the same everywhere.

// storeDoc is line-cli's own folder, as the help names it.
const storeDoc = `%LOCALAPPDATA%\linecli`

// storePath names a file or folder in line-cli's own folder.
func storePath(name string) string { return storeDoc + `\` + name }

// aboutSource says what line-cli reads, at the top of the full help.
var aboutSource = "line-cli reads your own LINE account (chats, contacts, members, messages, shared files) from LINE for PC's encrypted database on this PC" + inFull(", or from the history of its own sign-in (line login)")

// videoFrameDoc is where a sent video's preview frame comes from.
const videoFrameDoc = "the frame Windows shows for it in File Explorer"

// psText says how to pass message text on Windows PowerShell 5.1.
const psText = "Windows PowerShell 5.1 splits arguments that contain double quotes and pipes non-ASCII as '?', so there use --message-file (a UTF-8 file, e.g. written with Set-Content -Encoding UTF8), or set [Console]::OutputEncoding and $OutputEncoding to UTF-8 before piping to --stdin. In PowerShell 7 and Git Bash, --message works when the whole text is quoted as one argument, except that Git Bash (MSYS) silently rewrites an argument starting with '/' (also --message=/...) into a Windows path such as C:/Program Files/Git/...: there pass such text with --stdin or --message-file, or set MSYS_NO_PATHCONV=1 (send warns on stderr when it runs under Git Bash and the text starts with a drive path)."

// messageTextDoc says how to pass message text in this system's shells.
const messageTextDoc = "message text on Windows: " + psText

// updateRunDoc says how line update runs the install command.
const updateRunDoc = "runs that command in Windows PowerShell"

// dbNotFoundDoc explains DB_NOT_FOUND.
var dbNotFoundDoc = "there is nothing to read yet. LINE for PC: no LINE data was found for this Windows user (%LOCALAPPDATA%\\LINE\\Data), so LINE for PC must be installed and signed in once." + inFull(" A line-cli login without saved history: run 'line sync'. 'line login' without arguments shows which account is in use.")

// uninstallDoc is what line uninstall removes.
var uninstallDoc = [2]string{
	"Delete line-cli, its entry on the user PATH, its skill for AI agents and everything in " + storeDoc + ": the key cache, the send log, previews and downloads" + inFull(", and line-cli's own logins with their saved passwords, chat histories and history backups") + ". Then check that they are gone." + inFull(" It does not sign those logins out on LINE: for that the user runs line logout first."),
	"刪除 line-cli、使用者 PATH 上的項目、AI agent 的 skill，以及 " + storeDoc + " 裡的所有資料：金鑰快取、送出紀錄、預覽與下載的檔案" + inFull("，還有 line-cli 自己的登入資料、儲存的密碼、聊天紀錄與備份") + "，並確認都已刪除。" + inFull("這不會登出 LINE 上的裝置；要登出請先執行 line logout。"),
}
