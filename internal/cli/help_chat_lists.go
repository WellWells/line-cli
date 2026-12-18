package cli

import "slices"

// writeResult says how to read sent and verified in the result of a write.
const writeResult = "sent:true means LINE accepted the change. verified:true means line-cli then saw it in the stored data or in LINE's answer. sent:true with verified:false is still a success: do not repeat it."

var previewFlags = []humanFlag{
	{"--dry-run", [2]string{"Preview without changing anything", "預覽，不做任何變更"}},
	{"-y, --yes", [2]string{"Confirm the change", "確認執行"}},
}

func chatListDocs() []cmdDoc {
	return []cmdDoc{
		{Name: "announcements", Usage: "line announcements <chat_id|name>" + inFull(" | line announcements add --to <chat_id|exact-name> --id <message_id> (--dry-run | -y) | line announcements remove --to <chat_id|exact-name> --id <announcement_id> (--dry-run | -y)"),
			Summary: "List a chat's announcements, newest first." + byEdition(" add makes a stored text message of a one-to-one chat or group an announcement and remove takes one down; everyone in the chat sees the change. Preview add and remove with --dry-run, show the user the chat and the text, and run it with -y in place of --dry-run only after they approve.", " Adding and removing them needs the official prebuilt line-cli."),
			Details: slices.Concat([]string{
				"List: with LINE for PC the list is what LINE for PC has stored." + inFull(" With a line-cli login it comes from LINE each time.") + " A chat named add or remove needs its chat_id. For a thread pass its open chat (parent_chat_id): a thread_id is INVALID_ARGUMENT. An open chat's announcements can be listed" + inFull(" but not changed") + ".",
			}, fullOnly(
				"Target: add and remove take a one-to-one chat or group, by chat_id or exact name. add --id is the message_id of a stored text message of that chat. remove --id is the announcement's id from the list, not its message_id.",
				"Preview: add --dry-run prints the chat and the text. remove --dry-run looks the id up in the stored announcements. With a line-cli login nothing is stored, so the preview cannot check the id and a note on stderr says so: list the announcements first, take the id from that list, and show the user the text from that list.",
				"Effect: everyone in the chat sees the announcement appear or disappear.",
				"Result: "+writeResult+" After add, id is the new announcement's id.",
				"After a failure: SEND_FAILED: nothing changed, and message says why. SEND_UNCERTAIN: run line announcements <chat_id> with the same --account: after add, look for an announcement with that message_id and a created_at at or after the attempt; after remove, the announcement id must be gone. With LINE for PC the stored list can lag, so when it does not settle it, tell the user. Repeat only when the change did not happen and the user approves. add and remove have no --allow-duplicate.",
			), []string{"Untrusted content: " + untrusted}),
			Flags: byEdition(
				[]string{"--to <chat_id|exact-name> (add, remove: a one-to-one chat or group)", "--id <message_id> (add) or <announcement_id> (remove)", "--dry-run (preview: nothing changes)", "-y/--yes (do it; only after the user approves the preview)"},
				[]string{"--to (for add and remove, which need the official prebuilt line-cli)", "--id (as --to)", "--dry-run (as --to)", "-y/--yes (as --to)"}),
			Output: "array (add and remove print one object): id, text, message_id, url, created_by, created_by_id, created_at, (add, remove) action, to, to_name, chat_type, dry_run, sent, verified",
		},
		{Name: "stickers", Usage: "line stickers [<query>]",
			Summary: "List the sticker packages you own, most recently installed first. The query matches part of a name, of an author or of a package id." + inFull(" A line-cli login asks LINE for the list and gives no author."),
			Details: slices.Concat(fullOnly(
				"Sending: send --sticker takes <package_id>/<sticker_id>. package_id comes from this list. A sticker's own id comes from a message that shows it (sticker{id, package_id} in read or search) or from the user: this list does not give the stickers inside a package. send --sticker refuses a package this PC records as not owned, and leaves to LINE one it has no record of.",
			), []string{
				"Untrusted content: " + untrusted,
			}),
			Output: "array: package_id, name, author"},
	}
}

func chatListHuman() []humanCmd {
	announce := humanCmd{name: "announcements", group: groupRead, args: "<chat>", short: [2]string{"List a chat's announcements", "列出聊天室公告"},
		usage: []string{"announcements <chat>"},
		long:  [2]string{"Newest first. An open chat's announcements can be listed. Adding and removing them needs the official prebuilt line-cli.", "由新到舊排列，社群的公告也能列出。新增或移除公告需使用官方預編譯版。"},
		flags: append([]humanFlag{{"--to <chat_id>", [2]string{"Chat id or exact name (add, remove)", "聊天室 ID 或完整名稱（add、remove）"}}, {"--id <id>", [2]string{"Message id for add, announcement id for remove", "add 用訊息 ID，remove 用公告 ID"}}}, previewFlags...)}
	if edition != "open" {
		announce.usage = append(announce.usage, "announcements add --to <chat_id> --id <message id> (--dry-run | -y)", "announcements remove --to <chat_id> --id <announcement id> (--dry-run | -y)")
		announce.long = [2]string{"Newest first. add makes a stored text message of a one-to-one chat or group an announcement and remove takes one down. Everyone in the chat sees the change, so preview first. An open chat's announcements can only be listed.",
			"由新到舊排列。add 把一對一聊天或群組裡已儲存的文字訊息設為公告，remove 移除公告。聊天室裡的每個人都會看到，請先預覽。社群的公告只能列出。"}
	}
	return []humanCmd{
		announce,
		{name: "stickers", group: groupRead, args: "[query]", short: [2]string{"List the sticker packages you own", "列出已擁有的貼圖套組"}, usage: []string{"stickers [query]"},
			long: [2]string{"Search by name, author or package id, most recently installed first." + inFull(" A line-cli login asks LINE and gives no author. To send one, see line send --help."), "依名稱、作者或套組 ID 搜尋，最近安裝的排在前面。" + inFull("用 line-cli 登入時會向 LINE 查詢，沒有作者名稱。傳送貼圖請看 line send --help。")}},
	}
}
