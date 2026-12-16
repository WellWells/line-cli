package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/WellWells/line-cli/internal/line"
)

// Help for people: 'line', 'line help' and '<command> --help' print a
// short overview or one command, in English or Traditional Chinese (lang.go).
// Agents read the skill (skills/line-cli/SKILL.md) and 'help --json' instead.

type humanFlag struct {
	flag string    // as typed, e.g. "--since TIME"
	text [2]string // English, Traditional Chinese
}

type humanCmd struct {
	name  string
	group int       // overview section: groupRead, groupOnline or groupSetup; -1 to leave it out
	args  string    // shown after the name in the overview
	short [2]string // Start with a verb and say what the command shows or changes.
	usage []string  // usage lines, after "line "
	long  [2]string // the command's own help
	flags []humanFlag
}

const (
	groupRead = iota
	groupOnline
	groupSetup
)

var groupTitles = [][2]string{
	{"Read (read-only)", "讀取（唯讀）"},
	{"Online (with LINE for PC as the source, LINE must be running)", "連網（來源是 LINE 電腦版時，需要開著 LINE）"},
	{"Setup", "設定"},
}

// openOnlineTitle replaces the online section's title in an open build.
var openOnlineTitle = [2]string{"Official prebuilt build only (not in this open build)", "只有官方預編譯版才有（open 版沒有）"}

var unreadSummary = [2]string{"List unread messages by chat without marking them as read", "列出各聊天室的未讀訊息，不會標為已讀"}

func defaultN(n int) [2]string {
	return [2]string{fmt.Sprintf("(default %d)", n), fmt.Sprintf("（預設 %d）", n)}
}

func humanLimit(what [2]string, def int) humanFlag {
	d := defaultN(def)
	return humanFlag{"--limit N", [2]string{"At most N " + what[0] + " " + d[0], "最多 N " + what[1] + d[1]}}
}

var (
	flagSince    = humanFlag{"--since TIME", [2]string{"From this time, e.g. 2026-10-01 or '2026-10-01 18:00'", "從這個時間開始，例如 2026-10-01 或 '2026-10-01 18:00'"}}
	flagUntil    = humanFlag{"--until TIME", [2]string{"Up to this time (inclusive)", "到這個時間為止（含）"}}
	flagChat     = humanFlag{"--chat <chat>", [2]string{"Only this chat", "只看這個聊天室"}}
	flagChatType = humanFlag{"--chat-type TYPE", [2]string{"Only chats of this type: personal, group, open, ...", "只看這種類型的聊天室：personal、group、open 等"}}
	flagFrom     = humanFlag{"--from NAME", [2]string{"Only from this person (me for yourself)", "只看這個人傳的（me 代表自己）"}}
	flagOrder    = humanFlag{"--order desc|asc", [2]string{"Newest first (desc, default) or oldest first", "新的在前（desc，預設）或舊的在前"}}
	flagOffline  = humanFlag{"--offline", [2]string{"Only what this PC stores; never contact LINE's server", "只讀本機資料，不連到 LINE 伺服器"}}
)

func humanCmds() []humanCmd {
	return withHumanFormats(withBuildHuman([]humanCmd{
		{name: "help", group: -1, args: "[command]",
			short: [2]string{"Show help", "顯示說明"},
			usage: []string{"help [command|topic] [--json]"},
			long:  [2]string{"Show the command overview or help for one command or topic. Add --json for machine-readable help. Topics include glossary, semantics, recipes, safety and errors.", "顯示指令總覽、個別指令或主題的說明。加上 --json 可輸出機器可讀的說明。可查詢的主題有 glossary、semantics、recipes、safety 和 errors。"},
			flags: []humanFlag{{"--json", [2]string{"The machine-readable help, for AI agents", "給 AI agent 的機器可讀說明"}}}},
		{name: "status", group: groupRead,
			short: [2]string{"Check whether LINE is running and how current the local data is", "檢查 LINE 是否正在執行，以及本機資料是否最新"},
			usage: []string{"status"},
			long:  [2]string{"Show whether LINE is running, the active account's local database timestamps, how many messages are stored and their span, and chats with missing activity." + inFull(" Every account line-cli knows is listed with its sign-in state."), "顯示 LINE 是否在執行、目前帳號的本機資料庫寫入時間、已保存的訊息數與範圍，以及還有訊息未同步的聊天室。" + inFull("也會列出所有帳號的登入狀態。")}},
		{name: "chats", group: groupRead, args: "[name|id]",
			short: [2]string{"List chats and their chat_id", "列出聊天室與 chat_id"},
			usage: []string{"chats [name|id] [--chat-type TYPE] [--limit N]"},
			long:  [2]string{"List chats, most recently active first. Filter by part of a name, a chat_id or the first four or more characters of a chat_id.", "列出聊天室，最近有活動的排在前面。可用部分名稱、完整 chat_id 或 chat_id 的前四個以上字元篩選。"},
			flags: []humanFlag{flagChatType, humanLimit([2]string{"chats", "個聊天室"}, line.DefaultChatsLimit)}},
		{name: "contacts", group: groupRead, args: "[name|id]",
			short: [2]string{"List contacts, yourself included", "列出聯絡人（包含自己）"},
			usage: []string{"contacts [name|id] [--include-members] [--limit N]"},
			long:  [2]string{"List your contacts, you first. A name or id looks people up.", "列出聯絡人，自己排第一個。給名稱或 id 可以查詢特定的人。"},
			flags: []humanFlag{{"--include-members", [2]string{"Also open-chat members", "一併列出社群成員"}}, humanLimit([2]string{"people", "人"}, line.DefaultContactsLimit)}},
		{name: "members", group: groupRead, args: "<chat>",
			short: [2]string{"List chat members", "列出聊天室成員"},
			usage: []string{"members <chat> [--limit N]"},
			long:  [2]string{"List the people in a chat. Groups include pending invitees. For open chats, the list covers only the members LINE has seen.", "列出聊天室成員。群組也會列出已受邀、尚未加入的人。社群只會列出 LINE 已記錄的成員。"},
			flags: []humanFlag{humanLimit([2]string{"members", "位成員"}, line.DefaultMembersLimit)}},
		{name: "read", group: groupRead, args: "<chat>",
			short: [2]string{"Read messages (--since, --until, --around <id>)", "讀取訊息（--since、--until、--around <id>）"},
			usage: []string{"read <chat> [--since TIME] [--until TIME] [--limit N] [--max-threads N] [--offline]", "read --around <id> [<chat>] [--limit N]"},
			long: [2]string{fmt.Sprintf("Read a chat's messages, oldest first: the newest %d, or up to %d in a --since/--until range. Open chats come with the replies in their threads, and a thread (t...) with all its replies. LINE for PC does not store those replies, or open-chat messages it has not synced yet, so read gets them from LINE's server (LINE must be running); without it, or with --offline, read shows what this PC stores.", line.DefaultReadLimit, line.DefaultReadRangeLimit),
				fmt.Sprintf("讀取聊天室的訊息，舊的在前：預設是最新 %d 則；指定 --since、--until 時，最多 %d 則。社群聊天會連同討論串裡的回覆一起列出，指定討論串（t 開頭）就列出它的所有回覆。LINE 電腦版不會保存這些回覆，社群裡還沒同步的訊息也不在本機，read 會從 LINE 伺服器取得（LINE 必須在執行）；連不上或加了 --offline 時，就只列出本機有的訊息。", line.DefaultReadLimit, line.DefaultReadRangeLimit)},
			flags: []humanFlag{flagSince, flagUntil,
				{"--around <id>", [2]string{"The messages around one message (an id from read or search)", "某則訊息的前後文（id 來自 read 或 search）"}},
				{"--limit N", [2]string{"At most N messages (in an open chat, thread replies are added)", "最多 N 則（社群聊天的討論串回覆另外加上）"}},
				{"--max-threads N", [2]string{fmt.Sprintf("Open chats: read the replies of at most N threads (default %d)", line.DefaultReadThreads), fmt.Sprintf("社群聊天：最多讀取 N 個討論串的回覆（預設 %d 個）", line.DefaultReadThreads)}},
				flagOffline}},
		{name: "search", group: groupRead, args: "[text]",
			short: [2]string{"Search messages across chats (--from, --chat, --since)", "搜尋各聊天室的訊息（--from、--chat、--since）"},
			usage: []string{"search [text] [--chat <chat>] [--from NAME] [--type TYPE] [--chat-type TYPE] [--since TIME] [--until TIME] [--limit N] [--order desc|asc]"},
			long:  [2]string{"Search messages in every chat, newest first. Every word must appear; words in double quotes must appear together.", "搜尋所有聊天室的訊息，新的在前。每個詞都要出現；用雙引號括起來的詞要連在一起出現。"},
			flags: []humanFlag{flagChat, flagFrom,
				{"--type TYPE", [2]string{"Only this kind of message: text, image, file, url, ...", "只看這種訊息：text、image、file、url 等"}},
				flagChatType, flagSince, flagUntil, humanLimit([2]string{"messages", "則"}, line.DefaultSearchLimit), flagOrder}},
		{name: "find-file", group: groupRead, args: "[name]",
			short: [2]string{"Find files shared in chats", "找聊天室裡分享過的檔案"},
			usage: []string{"find-file [name] [--ext EXT] [--chat <chat>] [--chat-type TYPE] [--from NAME] [--since TIME] [--until TIME] [--limit N] [--order desc|asc] [--no-local]"},
			long:  [2]string{"Find shared files by file name, newest first; local_path shows where this PC already has one.", "依檔名找分享過的檔案，新的在前；這台電腦已經有的檔案會附上 local_path。"},
			flags: []humanFlag{{"--ext EXT", [2]string{"Only this extension, e.g. pdf", "只看這種副檔名，例如 pdf"}},
				flagChat, flagChatType, flagFrom, flagSince, flagUntil, humanLimit([2]string{"files", "個檔案"}, line.DefaultFindFileLimit), flagOrder,
				{"--no-local", [2]string{"Do not look for copies on this PC", "不檢查這台電腦上有沒有檔案"}}}},
		{name: "stats", group: groupRead, args: "<chat>",
			short: [2]string{"Count messages (--by sender|day|hour|type)", "統計訊息數量（--by sender|day|hour|type）"},
			usage: []string{"stats <chat> [--by sender|day|hour|type] [--since TIME] [--until TIME] [--limit N] [--include-events]"},
			long:  [2]string{"Count a chat's messages without reading them.", "統計聊天室的訊息數量，不讀出內容。"},
			flags: []humanFlag{{"--by sender|day|hour|type", [2]string{"Count per sender (default), day, hour or type", "依發話者（預設）、日期、時段或類型分組"}},
				flagSince, flagUntil, humanLimit([2]string{"groups", "組"}, line.DefaultStatsLimit),
				{"--include-events", [2]string{"Also count system events and unsent messages", "也計入系統事件與收回的訊息"}}}},
		{name: "unread", group: groupRead,
			short: unreadSummary,
			usage: []string{"unread [--include-official] [--include-hidden] [--limit-chats N] [--per-chat-limit N] [--offline]"},
			long:  [2]string{unreadSummary[langEN] + ". Each chat's messages appear oldest first. With LINE running, the full edition can fetch unread open-chat messages missing from this PC. Use --offline to read only local data.", unreadSummary[langZhTW] + "。每個聊天室內的訊息由舊到新排列。LINE 正在執行時，完整版可以從伺服器取得本機尚未同步的社群未讀訊息。加上 --offline 就只讀本機資料。"},
			flags: []humanFlag{{"--include-official", [2]string{"Also official accounts", "也包含官方帳號"}},
				{"--include-hidden", [2]string{"Also hidden chats", "也包含隱藏的聊天室"}},
				{"--limit-chats N", [2]string{"At most N chats " + defaultN(line.DefaultUnreadChats)[0], "最多 N 個聊天室" + defaultN(line.DefaultUnreadChats)[1]}},
				{"--per-chat-limit N", [2]string{"At most N messages per chat " + defaultN(line.DefaultUnreadPerChat)[0], "每個聊天室最多 N 則" + defaultN(line.DefaultUnreadPerChat)[1]}},
				flagOffline}},
		{name: "watch", group: groupRead, args: "[chat]",
			short: [2]string{"Show new messages as LINE saves them on this PC", "持續顯示 LINE 剛存到本機的新訊息"},
			usage: []string{"watch [chat] [--interval N] [--count N] [--timeout N] [--include-official]"},
			long: [2]string{"Follow this PC's LINE data and print each new message on its own line, until Ctrl+C. Give a chat to follow only that one. LINE must be running. It only reads what LINE PC stores, so thread replies and open chats LINE has not synced do not appear.",
				"持續讀取這台電腦的 LINE 資料，每則新訊息印成一行，按 Ctrl+C 結束。指定聊天室就只看那一個。LINE 必須開著。只讀得到 LINE 電腦版存下的內容，討論串的回覆和還沒同步的社群訊息不會出現。"},
			flags: []humanFlag{{"--interval N", [2]string{"Look every N seconds (default 2)", "每 N 秒檢查一次（預設 2）"}},
				{"--count N", [2]string{"Stop after N messages", "收到 N 則訊息後結束"}},
				{"--timeout N", [2]string{"Stop after N seconds", "N 秒後結束"}},
				{"--include-official", [2]string{"Also show official accounts", "也顯示官方帳號"}}}},
		{name: "preview", group: groupRead, args: "<chat>",
			short: [2]string{"Save cached images and video thumbnails", "存下本機快取的圖片與影片縮圖"},
			usage: []string{"preview <chat> [--since TIME] [--until TIME] [--limit N] [--out DIR]"},
			long: [2]string{"Save the images and video thumbnails LINE cached on this PC, decrypted, without going online. " + inFull("With a line-cli login nothing is cached, so the thumbnails come from LINE's server. ") + "For full size, use download.",
				"把 LINE 快取在這台電腦的圖片與影片縮圖解密存檔，不連網。" + inFull("使用 line-cli 自己的登入時沒有本機快取，縮圖改從 LINE 伺服器取得。") + "要原尺寸請用 download。"},
			flags: []humanFlag{flagSince, flagUntil, humanLimit([2]string{"images", "張"}, line.DefaultPreviewLimit),
				{"--out DIR", [2]string{"Save to DIR (default " + storePath("media") + ")", "存到 DIR（預設 " + storePath("media") + "）"}}}},
		{name: "download", group: groupOnline, args: "<chat>",
			short: [2]string{"Download shared files (--media adds images, videos, voice)", "下載分享的檔案（--media 包含原圖、影片、語音）"},
			usage: []string{"download <chat> [--since TIME] [--until TIME] [--limit N] [--out DIR] [--media]", "download --id <id> [--out DIR]"},
			long:  [2]string{"Download a chat's shared files from LINE's server, decrypted. Files expire about 7 days after they were sent.", "從 LINE 伺服器下載聊天室分享的檔案並解密存檔。檔案大約在傳送 7 天後過期。"},
			flags: []humanFlag{{"--id <id>", [2]string{"Just this message's file, image, video or voice message", "只下載這則訊息的檔案、圖片、影片或語音"}},
				flagSince, flagUntil, humanLimit([2]string{"files", "個檔案"}, line.DefaultDownloadLimit),
				{"--out DIR", [2]string{"Save to DIR (default " + storePath("downloads") + ")", "存到 DIR（預設 " + storePath("downloads") + "）"}},
				{"--media", [2]string{"Also full-size images, videos and voice messages", "也下載原尺寸圖片、影片與語音"}}}},
		notesHuman(),
		albumsHuman(),
		{name: "react", group: groupOnline, args: "--to <chat_id> --id <id>",
			short: [2]string{"Add or remove your reaction to a message (--dry-run first, then -y)", "加入或收回你對訊息的表情回應（先 --dry-run，確認後加 -y）"},
			usage: []string{"react --to <chat_id> --id <id> (--reaction <name> | --remove) (--dry-run | -y)"},
			long: [2]string{"Add your reaction to a message stored on this PC, or remove it. Works in one-to-one chats and groups. The other people in the chat can see it.",
				"對這台電腦存有的訊息按表情回應，或收回回應。可用於 1 對 1 聊天和群組。聊天裡的其他人都看得到。"},
			flags: []humanFlag{{"--to <chat_id>", [2]string{"The chat the message is in", "訊息所在的聊天室"}},
				{"--id <id>", [2]string{"The message", "要回應的訊息"}},
				{"--reaction <name>", [2]string{"nice, love, fun, amazing, sad or omg", "nice、love、fun、amazing、sad 或 omg"}},
				{"--remove", [2]string{"Remove your reaction", "收回你的回應"}},
				{"--dry-run", [2]string{"Show what would be done, without doing it", "只顯示內容，不實際執行"}},
				{"-y, --yes", [2]string{"Do it", "確定執行"}}}},
		{name: "unsend", group: groupOnline, args: "--to <chat_id> --id <id>",
			short: [2]string{"Take back a message you sent (--dry-run first, then -y)", "收回你送出的訊息（先 --dry-run，確認後加 -y）"},
			usage: []string{"unsend --to <chat_id> --id <id> (--dry-run | -y)"},
			long: [2]string{"Take back your own message. LINE decides whether it still can be, and the result tells you. It cannot be undone, and people may already have read it.",
				"收回你自己送出的訊息。還能不能收回由 LINE 決定，結果會顯示成功或失敗。收回後無法復原，對方也可能已經看過。"},
			flags: []humanFlag{{"--to <chat_id>", [2]string{"The chat the message is in", "訊息所在的聊天室"}},
				{"--id <id>", [2]string{"The message", "要收回的訊息"}},
				{"--dry-run", [2]string{"Show what would be done, without doing it", "只顯示內容，不實際執行"}},
				{"-y, --yes", [2]string{"Do it", "確定執行"}}}},
		{name: "update", group: groupOnline,
			short: [2]string{"Check for a line-cli update (-y installs it without asking)", "檢查 line-cli 是否有新版本（加 -y 直接安裝更新）"},
			usage: []string{"update [-y]"},
			long: [2]string{"Check GitHub for a newer line-cli release. At a console, confirm with y to install the update. Without a console, the command only reports the result. Pass -y in either case to install an available update without prompting. The daily update check prints a notice on stderr when an update is available. Set LINECLI_NO_UPDATE_NOTIFIER=1 to disable that check.",
				"到 GitHub 檢查 line-cli 是否有新版本。在主控台回答 y 就會安裝更新。沒有主控台時，預設只顯示檢查結果。兩種情況都可以加 -y 直接安裝新版本。每日自動檢查若發現新版本，會在 stderr 顯示通知。設定 LINECLI_NO_UPDATE_NOTIFIER=1 可關閉每日檢查。"},
			flags: []humanFlag{{"-y, --yes", [2]string{"Update without asking", "不詢問，直接更新"}}}},
		{name: "send", group: groupOnline, args: "--to <chat_id>",
			short: [2]string{"Send text, files, photos or videos as you (--dry-run first, then -y)", "用你的帳號傳送文字、檔案、照片或影片（先 --dry-run，確認後加 -y）"},
			usage: []string{
				"send --to <chat_id> (--message TEXT | --message-file FILE | --stdin) [--reply-to <id>] [--mention <who> ...] [--mention-all] (--dry-run | -y)",
				"send --to <chat_id> --file PATH [--file PATH ...] [--as-file | --as-voice] [--message TEXT] (--dry-run | -y)",
			},
			long: [2]string{"Send a text message, files, photos or videos as you to a one-to-one chat or a group. Each file goes as its own message, after the text if there is one; JPEG, PNG and GIF images go as photos (a moving GIF plays in the chat) and H.264 MP4 videos as videos that play in the chat; other videos (HEVC, MOV, AVI ...) go as files. --as-voice sends recordings as voice messages that play in the chat; they must be AAC sound in an .m4a file, as LINE records them. Only file types LINE allows can be sent (programs such as .exe cannot; put them in a ZIP file). A JPEG goes without its location (GPS), as LINE sends it. LINE keeps a file on its server for 7 days and takes up to 1 GB per file. Check it with --dry-run, then send it with -y.",
				"以你的身分傳送文字訊息、檔案、照片或影片到 1 對 1 聊天或群組。每個檔案各送一則訊息，有文字時先送文字；JPEG、PNG、GIF 圖片會以照片送出（會動的 GIF 在聊天裡直接播放），H.264 編碼的 MP4 影片會以可在聊天裡直接播放的影片送出；其他影片（HEVC、MOV、AVI 等）以檔案送出。加 --as-voice 會把錄音以可在聊天裡直接播放的語音訊息送出，檔案必須是 .m4a 格式的 AAC 音訊，和 LINE 錄的語音相同。只能傳送 LINE 允許的檔案類型（.exe 這類程式不行，請先壓成 ZIP）。JPEG 照片會和 LINE 一樣去除拍攝位置（GPS）再送出。LINE 伺服器上的檔案保留 7 天，每個檔案上限 1 GB。先用 --dry-run 確認，再加 -y 送出。"},
			flags: []humanFlag{{"--to <chat_id>", [2]string{"The chat to send to", "要傳送到的聊天室"}},
				{"--message TEXT", [2]string{"The text", "訊息文字"}},
				{"--message-file FILE", [2]string{"Read the text from a UTF-8 file (safest in Windows PowerShell)", "從 UTF-8 檔案讀取文字（在 Windows PowerShell 最安全）"}},
				{"--stdin", [2]string{"Read the text from standard input", "從標準輸入讀取文字"}},
				{"--file PATH", [2]string{"Send this file; repeat for more files (up to 50); wildcards such as *.pdf work", "傳送這個檔案；要傳多個就重複指定（最多 50 個）；可用 *.pdf 這類萬用字元"}},
				{"--as-file", [2]string{"Send images and videos as files, not as photos or videos", "圖片和影片都以檔案送出，不以照片或影片送出"}},
				{"--as-voice", [2]string{"Send the files as voice messages (AAC sound in an .m4a file)", "以語音訊息送出（.m4a 檔裡的 AAC 音訊）"}},
				{"--dry-run", [2]string{"Show the message without sending it", "只顯示訊息，不送出"}},
				{"-y, --yes", [2]string{"Send it", "確定送出"}},
				{"--allow-duplicate", [2]string{"Send even if the same text or file went to this chat in the last 10 minutes", "10 分鐘內送過相同內容或檔案時，仍然送出"}},
				{"--reply-to <id>", [2]string{"Reply to that message of the chat, quoting it as LINE's Reply does", "回覆這個聊天裡的那則訊息，像 LINE 的「回覆」一樣引用它"}},
				{"--mention <who>", [2]string{"Tag a group member where the text says @name: their id, exact name, or <word>=<id>; repeat for more people", "標記群組成員，文字裡要寫 @名字：可用成員 id、完整名字或 <文字>=<id>；要標記多人就重複指定"}},
				{"--mention-all", [2]string{"Tag everyone where the text says @All", "標記所有人，文字裡要寫 @All"}}}},
		{name: "init", group: -1, args: "[--forget]",
			short: byEdition([2]string{"Check native credentials or refresh the desktop database key", "檢查原生登入憑證或更新桌面版資料庫金鑰"},
				[2]string{"Refresh the database key", "更新資料庫金鑰"}),
			usage: []string{"init [--forget]"},
			long: byEdition([2]string{"In desktop mode, refresh the cached database key, starting LINE if needed. With a native login, validate the credentials saved by line-cli.", "桌面模式會重新取得並快取資料庫金鑰，必要時會啟動 LINE。原生模式會檢查 line-cli 保存在本機的登入憑證。"},
				[2]string{"Refresh the cached database key, starting LINE if needed.", "重新取得並快取資料庫金鑰，必要時會啟動 LINE。"}),
			flags: []humanFlag{{"--forget", [2]string{byEdition("Delete the desktop key cache", "Delete the key cache"), byEdition("刪除桌面版的金鑰快取", "刪除金鑰快取")}}}},
		{name: "skill", group: groupSetup, args: "install",
			short: [2]string{"Install the line-cli skill for AI agents", "安裝供 AI agent 使用的 line-cli 操作指南"},
			usage: []string{"skill install [--agent LIST] [--update] [-y]", "skill uninstall", "skill"},
			long: [2]string{`install shows a checklist of AI agents, the ones on this PC ticked, and installs the line-cli skill for those you choose: in the shared folder ~\.agents\skills, which Codex, Cursor, GitHub Copilot, Gemini CLI and OpenCode read, and a copy for Claude Code (~\.claude\skills), Antigravity (~\.gemini\config\skills) and other agents. Your choice is saved, and updates keep to it without asking. uninstall removes the skill everywhere. Without either, print the skill.`,
				`install 會列出 AI agent 讓你勾選（這台電腦上有的會先勾好），把 line-cli 的 skill 裝給你選的 agent：本體放在共用資料夾 ~\.agents\skills（Codex、Cursor、GitHub Copilot、Gemini CLI、OpenCode 都讀這裡），Claude Code（~\.claude\skills）、Antigravity（~\.gemini\config\skills）等各放一份複本。你的選擇會記住，之後更新沿用，不再詢問。uninstall 會從所有地方移除。兩者都不加時，直接印出 skill 內容。`},
			flags: []humanFlag{{"--agent LIST", [2]string{"Install for these agents without asking, e.g. claude-code,antigravity (none: no agent)", "不詢問，直接裝給這些 agent，例如 claude-code,antigravity（none：都不裝）"}},
				{"--update", [2]string{"Keep to the saved choice; ask only the first time (the install script uses this)", "沿用記住的選擇，只有第一次才詢問（安裝腳本用這個）"}},
				{"-y, --yes", [2]string{"Do not ask: the saved choice, else the agents on this PC", "不詢問：沿用記住的選擇，沒有就裝給這台電腦上有的 agent"}}}},
		{name: "uninstall", group: groupSetup,
			short: [2]string{"Remove line-cli and its locally saved files", "移除 line-cli 及其保存在本機的檔案"},
			usage: []string{"uninstall [-y]"},
			long: [2]string{uninstallDoc[0] + " It asks first; -y skips the question. LINE and its data are not touched.",
				uninstallDoc[1] + "執行前會先詢問，加 -y 不詢問。LINE 本身和 LINE 的資料不受影響。"},
			flags: []humanFlag{{"-y, --yes", [2]string{"Do not ask", "不詢問"}}}},
		{name: "version", group: groupSetup,
			short: [2]string{"Show the line-cli version", "顯示 line-cli 版本"},
			usage: []string{"version"},
			long:  [2]string{"Print the line-cli version on one line.", "以一行文字顯示 line-cli 版本。"}},
	}))
}

// printOverview prints the short help 'line' and 'line help' show.
func printOverview(w io.Writer, l lang) {
	cmds := humanCmds()
	if edition == "open" {
		fmt.Fprintln(w, l.pick([2]string{
			"line-cli (open build) reads your own LINE PC data and never contacts LINE's servers.",
			"line-cli（open 版）讀取你自己電腦上的 LINE PC 資料，不會連到 LINE 伺服器。"}))
	} else {
		fmt.Fprintln(w, l.pick([2]string{"line-cli reads your own LINE account and sends messages as you.", "line-cli 讀取你自己的 LINE 帳號，也能以你的身分傳送訊息。"}))
		fmt.Fprintln(w, l.pick([2]string{"It reads LINE for PC on this computer, or signs in on its own. To start, run: line login", "資料來源是這台電腦上的 LINE 電腦版，或讓 line-cli 自己登入。第一次使用請執行：line login"}))
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, l.pick([2]string{"Usage: line <command> [arguments] [flags]", "用法：line <指令> [參數] [選項]"}))
	fmt.Fprintln(w, l.pick([2]string{"Example: line unread --text", "範例：line unread --text"}))
	width := 0
	for _, c := range cmds {
		if c.group >= 0 {
			width = max(width, len(strings.TrimSpace("line "+c.name+" "+c.args)))
		}
	}
	for g, title := range groupTitles {
		if g == groupOnline && edition == "open" {
			title = openOnlineTitle
		}
		fmt.Fprintf(w, "\n%s\n", l.pick(title))
		for _, c := range cmds {
			if c.group == g {
				fmt.Fprintf(w, "  %-*s  %s\n", width, strings.TrimSpace("line "+c.name+" "+c.args), l.pick(c.short))
			}
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, l.pick([2]string{
		"<chat> is a chat_id or part of a chat name. Data commands print JSON by default. Add --text for plain text,\n" +
			"or --human for a readable view (" + strings.Join(commandsWith(func(s formatSpec) bool { return s.human }), ", ") + ").\n" +
			"Help for a command: line <command> --help (or -h)\n" +
			"For AI agents: line help <command> --json for one command, or line help --json for the full reference.",
		"<chat> 可以是 chat_id 或聊天室名稱的一部分。資料指令預設輸出 JSON，加 --text 可改用純文字，\n" +
			"加 --human 可改看好讀的畫面（" + strings.Join(commandsWith(func(s formatSpec) bool { return s.human }), "、") + "）。\n" +
			"單一指令的說明：line <指令> --help（或 -h）\n" +
			"給 AI agent：用 line help <指令> --json 查單一指令，用 line help --json 查完整說明。",
	}))
}

// printCommandHelp prints one command's help for people; false if there is none.
func printCommandHelp(w io.Writer, l lang, name string) bool {
	for _, c := range humanCmds() {
		if c.name != name {
			continue
		}
		fmt.Fprintln(w, l.pick([2]string{"Usage:", "用法："}))
		for _, u := range c.usage {
			fmt.Fprintf(w, "  line %s\n", u)
		}
		fmt.Fprintf(w, "\n%s\n", l.pick(c.long))
		if c.group == groupOnline && edition == "open" {
			fmt.Fprintf(w, "\n%s\n", l.pick([2]string{"This command is not available in this open build.", "這個指令在 open 版無法使用。"}))
		}
		if len(c.flags) > 0 {
			fmt.Fprintf(w, "\n%s\n", l.pick([2]string{"Flags:", "參數："}))
			width := 0
			for _, f := range c.flags {
				width = max(width, len(f.flag))
			}
			for _, f := range c.flags {
				fmt.Fprintf(w, "  %-*s  %s\n", width, f.flag, l.pick(f.text))
			}
		}
		fmt.Fprintf(w, "\n%s\n", l.pick([2]string{
			"Global flags: --text, --compact, --jsonl, --out FILE" + inFull(", --account ACCOUNT (or all)") + ". Full reference: line help " + name + " --json",
			"通用參數：--text、--compact、--jsonl、--out FILE" + inFull("、--account 帳號（或 all）") + "。完整說明：line help " + name + " --json",
		}))
		return true
	}
	return false
}
