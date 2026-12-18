//go:build !windows

package cli

// What the help says on macOS; platform_windows.go has Windows'.

// storeDoc is line-cli's own folder, as the help names it.
const storeDoc = "~/Library/Application Support/linecli"

// storePath names a file or folder in line-cli's own folder.
func storePath(name string) string { return storeDoc + "/" + name }

// aboutSource says what line-cli reads, at the top of the full help. The
// open edition reads LINE for PC's data, which only Windows has.
var aboutSource = byEdition("line-cli signs in to your own LINE account as a computer of its own and reads its chats, contacts, members, messages and shared files from an encrypted copy on this Mac",
	"line-cli reads LINE for Windows data on a Windows PC; on macOS it has nothing to read")

// videoFrameDoc is where a sent video's preview frame comes from.
const videoFrameDoc = "the frame macOS Quick Look makes for it"

// messageTextDoc says how to pass message text in this system's shells.
const messageTextDoc = "message text: quote the whole text as one argument, or use --message-file (a UTF-8 file) or --stdin for long or multi-line text."

// updateRunDoc says how line update runs the install command.
const updateRunDoc = "runs that command with sh"

// dbNotFoundDoc explains DB_NOT_FOUND.
var dbNotFoundDoc = byEdition("no account line-cli signed in as itself is in use; the user signs in with 'line login qr' or 'line login ADDRESS'.",
	"this open build reads LINE for Windows data, which macOS does not have.")

// uninstallDoc is what line uninstall removes.
var uninstallDoc = byEdition([2]string{
	"Delete line-cli (the program install.sh installed), its skill for AI agents, " + storeDoc + " (saved logins and passwords, chat histories and their backups, send log, previews and downloads) and its key in the login keychain, then check that they are gone. It does not sign those logins out on LINE: for that the user runs line logout first.",
	"刪除 line-cli（install.sh 安裝的程式）、AI agent 的 skill、" + storeDoc + "（保存的登入與密碼、聊天紀錄與備份、送出紀錄、預覽與下載的檔案），以及登入鑰匙圈中的金鑰，並確認都已刪除。這不會登出 LINE 上的裝置；要登出請先執行 line logout。",
}, [2]string{
	"Delete line-cli (the program install.sh installed), its skill for AI agents and " + storeDoc + ", then check that they are gone.",
	"刪除 line-cli（install.sh 安裝的程式）、AI agent 的 skill，以及 " + storeDoc + "，並確認都已刪除。",
})
