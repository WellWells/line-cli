package cli

import (
	"fmt"
	"strings"

	"github.com/WellWells/line-cli/internal/line"
)

// readDetails is a command's details without the entries an edition leaves
// empty.
func readDetails(entries ...string) []string {
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if e != "" {
			out = append(out, e)
		}
	}
	return out
}

// Sentences and flags several of these commands share.
const (
	// chatArgNoted is for the commands that say on stderr which chat a name
	// resolved to; chatArgShown for those that only show it in their rows.
	chatArgNoted = "Chat argument: <chat_id|name> names one chat by the rules of read (line help read). When it is not an exact chat_id, a stderr note says which chat it resolved to."
	chatArgShown = "Chat argument: <chat_id|name> names one chat by the rules of read (line help read). Check chat_id and chat_name in the output to see which chat a name picked."

	privateFiles = "The saved files are private decrypted copies: keep them out of git repositories and shared folders."

	// openInLINE is the one way to sync a chat line-cli cannot fetch itself.
	openInLINE = "A stale chat syncs when the user opens it in LINE for PC, which can also mark it as read, so ask first."

	sinceFlag   = "--since T (from this time on)"
	untilFlag   = "--until T (up to this time)"
	orderFlag   = "--order desc|asc (desc: newest first, the default; asc: oldest first)"
	offlineFlag = "--offline (use only what this computer stores: do not contact LINE and do not start LINE for PC)"

	// senderFlag documents --from for search and find-file (Reader.senderMids).
	senderFlag = "--from me|id|name (me: every id you post under; id: a person id known from contacts, members or stored messages, or several separated by commas; name: matched exactly, else ignoring case, else as part of a name, and the first of these that matches decides; no match is SENDER_NOT_FOUND; a match of more than one person is SENDER_AMBIGUOUS with candidates; a name that matches only your own profiles selects every id you post under)"
)

// readDocs is the help of the commands that list and read: chats, people,
// messages, files and media.
func readDocs() []cmdDoc {
	return []cmdDoc{
		{
			Name:  "status",
			Usage: "line status",
			Summary: byEdition(
				"Show which account is read, whether LINE for PC is running, when the stored data was last written, how many messages are stored and which chats are stale. status reads files on this computer only: it does not sync, start LINE for PC or contact LINE. Read source first: line_running and the file times say how current the data is only when source is pc.",
				"Show whether LINE for PC is running, when its stored data was last written, how many messages are stored and which chats are stale. status reads files on this computer only: it does not start LINE for PC or contact LINE."),
			Details: readDetails(
				"Source: "+byEdition(
					"source pc means LINE for PC's data is read. source native means the history saved by a line-cli login is read: me, name (once it has synced), email (a password login) and login (qr or password) identify that login, signed_out is true when it is signed out with its history kept, and ended is true when LINE ended the sign-in. Before its first sync the login has no stored history, and note says so. When LINE for PC has a line-cli login's account signed in, line-cli reads LINE for PC's data for that account: source is pc, me, name and email are still given, and note says that no sign-in is needed.",
					"source is always pc in this open build, which reads LINE for PC's data. me, name, email, login, signed_out and ended are never given."),
				"Freshness: "+byEdition("With source pc, the", "The")+" stored data changes only while LINE for PC runs and syncs. line_running says whether a running LINE for PC was found. When it is false, the data ends at the later of db_modified_at and wal_modified_at."+
					inFull(" With source native, line_running does not affect what is read: check signed_out, ended and note instead."),
				"Stale chats: A chat is stale when the last message LINE knows of in it is not stored on this computer, or when LINE's last activity in it is more than 60 seconds newer than the newest stored message. stale_chats counts the stale chats that are neither hidden nor threads and gives up to 5 of their chat_ids, newest activity first. "+
					byEdition("With source pc, a stale chat syncs when the user opens it in LINE for PC, which can also mark it as read, so ask first; for an open chat, read fetches the missing messages without that.", openInLINE),
				"Stored data: messages counts the stored messages, events such as joins included. newest_message_at and oldest_message_at give their span. db_modified_at and wal_modified_at are the last writes to the database files, and db_size_bytes is the size of the database file. key_cached false means no saved key opens LINE for PC's database: messages, newest_message_at, oldest_message_at and stale_chats are absent, and line init or the next read command gets the key from LINE for PC again. note explains what is missing or could not be checked.",
				inFull("Accounts: accounts lists every account line-cli knows, as line accounts does."),
			),
			Output: "object: source (" + byEdition("native|pc), me, name, email (a password login), login (qr|password), signed_out, ended", "always pc in this open build), me, name, email, login, signed_out, ended (me to ended are never given in this open build)") +
				", line_running, db_path, db_size_bytes, db_modified_at, wal_modified_at, key_cached, messages, newest_message_at, oldest_message_at, stale_chats{count, chat_ids (up to 5, newest activity first)}, note" +
				inFull(", accounts{index, current, source, me, email, name, label, signed_out, ended, reads_pc, auto_relogin}"),
		},

		{
			Name:  "init",
			Usage: "line init [--forget]",
			Summary: byEdition(
				"Check that the account in use can be read. With LINE for PC, init gets the database key from LINE for PC again and saves it, starting LINE for PC when it is not running; read commands do the same when the saved key stops working. With a line-cli login, init only checks that the saved login can be read on this computer: it does not ask LINE whether the login is still accepted.",
				"Get the database key from LINE for PC again and save it, starting LINE for PC when it is not running. Read commands do the same when the saved key stops working."),
			Flags:  []string{"--forget (only delete LINE for PC's saved key, on Windows; the next read command gets the key again" + inFull("; a line-cli login is not affected") + ")"},
			Output: "object: ok, forgotten (only with --forget)",
		},

		{
			Name:    "chats",
			Usage:   "line chats [query] [--chat-type TYPE] [--folder NAME] [--limit N]",
			Summary: "List chats with their chat_id, name and type, most recently active first. Use it to find the chat_id that other commands take.",
			Details: []string{
				"Selection: query keeps a chat whose chat_id equals it, whose chat_id starts with it (at least 4 characters), or whose name contains it, ignoring case. A contact you gave a nickname also matches by their own name. --chat-type and --folder narrow the list further. A stderr note says when the list reached --limit.",
				"Order: The most recently active chat comes first, by the later of LINE's own update time for the chat and its newest stored message.",
				"Chat types: personal is a one-to-one chat with a person. official is a one-to-one chat with an official account. group is a group. open is an open chat. thread is a thread of an open chat: its name is the open chat's name followed by (thread), and parent_chat_id is the open chat. self is your own chat, named after you. multi is a multi-person chat that is not a group. unknown is a chat whose type line-cli cannot tell.",
				"Text output: --text prints one chat per line: type, name, last_message_at, chat_id.",
			},
			Flags: []string{
				"--chat-type " + strings.Join(line.ChatTypeNames(), "|") + " (only chats of this type; --type is an older name for it)",
				"--folder NAME (only chats in this folder (聊天室分類) of LINE for PC; NAME matches exactly, else ignoring case; an unknown NAME is INVALID_ARGUMENT and the message lists the folders" + inFull("; LINE keeps folders on each computer, so a line-cli login has none") + ")",
				limitFlag("--limit", "", line.DefaultChatsLimit),
			},
			Output: "array: " + accountColumnDoc() + "chat_id, name, type, last_message_at, parent_chat_id (thread: its open chat), member_count (group), hidden, muted (notifications off), pinned (these three only when true), folder (the folder of LINE for PC the chat is in)",
		},

		{
			Name:    "contacts",
			Usage:   "line contacts [query|id] [--limit N] [--include-members]",
			Summary: "List people with their contact_id and names: you, your contacts and, with --include-members, the open-chat members LINE has seen. A person's one-to-one chat_id is their contact_id.",
			Details: []string{
				"Selection: query keeps people whose display_name, nickname or profile_name contains it, ignoring case. An exact id returns that person from any source, open-chat members included. Without --include-members, a stderr note says how many open-chat members also match the query. A stderr note says when the list reached --limit.",
				"Order: You come first (is_me), then contacts who have a one-to-one chat, most recently active first, then the other contacts. --include-members merges open-chat members with those other contacts by their latest message.",
				"Contact types: type is given for contacts only. official is an official account. friend is a person in your friend list, including a friend you blocked, so friend does not show that the contact is unblocked. other is anyone else LINE keeps a contact record of, for example a group member who is not your friend.",
				"Text output: --text prints one person per line: display_name, contact_id (followed by \" (me)\" for you).",
			},
			Flags:  []string{limitFlag("--limit", "", line.DefaultContactsLimit), "--include-members (also list open-chat members)"},
			Output: "array: " + accountColumnDoc() + "contact_id, display_name (the name chats and senders show: your nickname for them if set, else their own name), profile_name (their own name, only when it differs from display_name), nickname (the name you gave them, only when set), is_me, chat_id (their one-to-one chat, when one exists), type (friend|official|other, contacts only), source (me|contact|open_chat_member), community (open-chat members: the name of their community)",
		},

		{
			Name:  "members",
			Usage: "line members <chat_id|name> [--query NAME] [--offline] [--limit N]",
			Summary: byEdition(
				"List who is in a chat: a group's members and pending invitees, an open chat's members, or you and the other person of a one-to-one chat. For an open chat, members asks LINE for the current members unless --offline. Check stderr before treating an open-chat list as current: a note says when it is the stored list, which is incomplete and can include people who left.",
				"List who is in a chat: a group's members and pending invitees, the members LINE for PC has seen in an open chat's community, or you and the other person of a one-to-one chat. This open build reads stored data only, so an open-chat list is incomplete and can include people who left; a stderr note says so."),
			Details: []string{
				chatArgNoted,
				"Groups: A group lists its members (state joined) and the people invited but not yet joined (state invited, invited true). When no member list is stored for the group, the people who sent messages in it are listed and a stderr note says so.",
				"Open chats: " + byEdition(
					"Online, an open chat's members come from LINE; with LINE for PC as the source this needs LINE for PC running and signed in. When more members exist than --limit, a stderr note says so: raise --limit or use --query. With --offline, when LINE cannot be asked, and always for a thread, the list is the members LINE has seen in the community: it is incomplete, includes people who left (see state), and a stderr note says so.",
					"An open chat or thread lists the members LINE for PC has seen in its community: the list is incomplete, includes people who left (see state), and a stderr note says so. The official prebuilt line-cli asks LINE for the current members."),
				"Query: --query requires an open chat; any other chat gives INVALID_ARGUMENT, so for a thread pass its parent_chat_id. " + byEdition(
					"Online, LINE searches the members' display names. With --offline, or when LINE cannot be asked, --query keeps the stored members whose name contains NAME, ignoring case, and the stderr note says the list is not complete.",
					"It keeps the stored members whose name contains NAME, ignoring case."),
				"Order: Current members come first, then invitees, then people who left. Within each, admins and a group's creator come first, then co-admins, then the members with the most messages in this chat.",
				"Text output: --text prints one member per line: name (followed by \" (me)\" for you), id, role, state, messages=N, last_sent_at.",
			},
			Flags:  []string{"--query NAME (open chats only: members whose display name matches NAME)", offlineFlag, limitFlag("--limit", "", line.DefaultMembersLimit)},
			Output: "array: id, name (the id when no profile of them is stored, which says nothing about whether they are a friend), is_me, role (group: creator; open chat: admin|co_admin|member), state (group: joined|invited; open chat: joined|left|kicked|banned|deleted|join_requested|rejected), invited, joined_at (" + byEdition("group or online open chat", "group") + "), chat_id (your one-to-one chat with them), message_count (their stored messages in this chat, events and unsent messages excluded), last_sent_at",
		},

		{
			Name:    "read",
			Usage:   "line read (<chat_id|name> [--since T] [--until T] [--max-threads N] [--offline] | --around <message_id> [<chat_id|name>] [--offline]) [--limit N]",
			Summary: fmt.Sprintf("Read one chat's messages, oldest first: by default the newest %d, or %d of a time range (the first ones from --since, or the last ones up to --until alone). Reading never marks messages as read. Stderr notes say which chat a name resolved to, when LINE knows of newer messages than are stored, and how to get the next page.", line.DefaultReadLimit, line.DefaultReadRangeLimit),
			Details: readDetails(
				"Selection: Without --since or --until, read returns the newest --limit messages. With --since it returns the first --limit messages from that time on. With only --until it returns the last --limit messages up to that time.",
				"Paging: Page older with --until <first sent_at> and newer with --since <last sent_at>; a stderr note gives the command when a page is full. Add --ids when paging. The next page repeats the messages of the boundary second, and only id tells a repeat from a different message with the same sent_at, sender and content. When a full page shares one sent_at, raise --limit, because the next page would start in the same second.",
				"Chat argument: <chat_id|name> is tried as an exact chat_id, then an exact name, then a name ignoring case, then the start of a chat_id (at least 4 characters) or part of a name. A contact you gave a nickname also matches by their own name. At each of these steps, threads and your own chat are picked only when no other chat matches there. Several matches give CHAT_AMBIGUOUS with candidates. The full name of a person without a one-to-one chat never picks a chat that only contains that name: it gives CHAT_NOT_FOUND, or CHAT_AMBIGUOUS listing those chats, so use search --from for that person. When the argument is not an exact chat_id, stderr says 'note: resolved \"<arg>\" -> <chat_id> (<type>, <name>)'.",
				fmt.Sprintf("Context: --around <message_id> returns that message with the messages around it in its chat: half of --limit before it, then the message, then the rest (by default %d before, the message and %d after). Take the id from search, read --ids, unread --ids or a reply_to. The chat argument may be left out; when given it must be the message's chat, otherwise INVALID_ARGUMENT. --around reads stored messages only, always prints id and cannot be combined with --since or --until."+inFull(" In an open chat or thread it also asks LINE, unless --offline, who reacted to that one message: its reactions are then LINE's current ones, with by. When LINE does not answer, the stored counts stay and a stderr note says why."), line.DefaultAroundLimit/2, line.DefaultAroundLimit-line.DefaultAroundLimit/2-1),
				"Message ids: read prints id only with --ids, with --around, with --fields naming id, or on a message that another message in the output replies to. --fields that leaves id out drops it, also with --ids or --around. read --around and download --id look an id up in the stored messages of the account in use; an id that is not stored gives INVALID_ARGUMENT."+
					inFull(" With LINE for PC as the source, the thread replies and missing open-chat messages that read fetches from LINE are not stored, so their ids do not work there, and search and stats do not see them."),
				"Open chats: LINE for PC stores an open chat (m...) only as far as it has synced it, and never the replies in its threads. "+byEdition(
					"Unless --offline, read adds what LINE has: the messages after the newest stored one, and the replies of each thread with activity in the time span of the page, merged in by sent_at. --limit counts the open chat's own messages, not replies. Replies after the last message of a page that --limit cut come with the next page (--since <last sent_at>). At most --max-threads threads are read, most recently active first; a stderr note says when more threads may have replies.",
					"This open build reads stored messages only and cannot fetch either from LINE: a stderr note says how many threads and replies are left out. Fetching them needs the official prebuilt line-cli."),
				"Threads: "+byEdition(
					"A thread (t...) returns its opening message and its replies, which read gets from LINE unless --offline. The time range and --limit apply to the opening message and the replies together, so the opening message can fall outside the page. LINE keeps thread replies for about 5 months: older replies are returned only if they are stored, and a stderr note says when a thread has fewer replies than LINE counts (thread_replies).",
					"In this open build a thread (t...) returns only the replies stored under it on this computer, usually none. Its opening message is in the open chat."),
				inFull("Online reads: Fetching from LINE only reads: nothing changes on LINE. With LINE for PC as the source it needs LINE for PC running and signed in, and network access for line-cli; what it fetches is not saved. With a line-cli login, read first refreshes the open chat from LINE and saves the replies it fetches, so later read and search find them. Each request takes about a second: progress notes go to stderr and a final note says what was read. When LINE cannot be reached (LINE for PC not running, a firewall, a rejected token), read still succeeds with the stored messages and a stderr note says why. A long gap is read only in part and a thread LINE does not return is left out, each with a note."),
				"Freshness: "+byEdition(
					"With LINE for PC as the source, read returns what LINE for PC has stored: a stderr note says when LINE knows of newer activity in the chat, and when LINE for PC is not running. With a line-cli login, read first gets the account's latest changes from LINE unless --offline; when that fails, a stderr note says so and read returns the history saved before.",
					"read returns what LINE for PC has stored. A stderr note says when LINE knows of newer activity in the chat, and when LINE for PC is not running."),
				"Text output: "+textColumns,
			),
			Flags: []string{
				sinceFlag,
				untilFlag,
				"--around <message_id> (the messages around this stored message)",
				fmt.Sprintf("--limit N (default %d, %d with a range, %d with --around, max %d)", line.DefaultReadLimit, line.DefaultReadRangeLimit, line.DefaultAroundLimit, line.MaxLimit),
				byEdition(
					fmt.Sprintf("--max-threads N (open chats: read the replies of at most N threads, default %d, max %d)", line.DefaultReadThreads, line.MaxReadThreads),
					"--max-threads N (accepted, but this open build reads no thread replies from LINE)"),
				offlineFlag,
			},
			Output: "array of messages: " + messageFields,
		},

		{
			Name:    "search",
			Usage:   "line search [text] [--chat <chat_id|name>] [--from WHO] [--mention WHO] [--type TYPE] [--chat-type TYPE] [--since T] [--until T] [--limit N] [--order desc|asc] [--offline]",
			Summary: "Search the stored messages of every chat, newest first, by the text they show and by filters. Search needs text or at least one filter. Use read --around <id> without a chat argument for the context of a hit.",
			Details: readDetails(
				"Matching: Every word must appear, anywhere and in any order. Words in \"double quotes\" must appear together as written; the quotes must reach line-cli, so in a shell pass '\"exact phrase\"' (a plain \"exact phrase\" arrives as two words). Matching ignores letter case, also beyond ASCII, and the difference between full-width and half-width letters, digits, symbols and spaces.",
				"Searched text: Search matches what a message shows: message text (call rows included), file names, link preview titles and descriptions, post titles and descriptions, contact card names, the alt text, text and buttons of cards, location addresses and titles, the words of a message sticker, and a renamed chat's new name. Hidden metadata never matches. Images, videos and voice messages have no text. Unsent messages and other events never match text, so text with --type unsent is INVALID_ARGUMENT.",
				"Filters: Without text, the filters alone select messages: --since alone lists every chat's messages from then on, newest first. For \"who tagged me today\" use --mention me with --since.",
				"Context: A hit's id works with read --around <id>. Leave the chat argument out: a stored thread reply shows its open chat as chat_id and its thread as thread_id, and it is stored under the thread, so passing that chat_id to read --around gives INVALID_ARGUMENT.",
				"Freshness: Search reads stored messages only. With --chat, a stderr note says when LINE knows of newer activity in that chat"+inFull(" (not with --account all, where no note means nothing)")+". "+byEdition(
					"With LINE for PC as the source, thread replies and the open-chat messages LINE for PC has not synced are not searched, even after read fetched them. With a line-cli login, search first gets the account's latest changes from LINE unless --offline; --chat on an open chat also refreshes that chat, and read saves the thread replies it fetches so that search finds them. Without --chat no open chat is refreshed, and a stderr note warns when open chats have newer activity than the saved messages.",
					"Search covers only what LINE for PC stored: usually no thread replies, and no open-chat messages it has not synced."),
				"Paging: Page older with --until <last sent_at>, or with --order asc page newer with --since <last sent_at>. The next page repeats the hits of the boundary second: drop them by id, which every hit has.",
				"Text output: --text prints one hit per line: chat_id, then the columns of read --text (sent_at, id, sender, me, type, content).",
			),
			Flags: []string{
				"--chat <chat_id|name> (only this chat, named by the rules of read; an open chat includes its stored thread replies)",
				senderFlag,
				"--mention me|all|id|name (me: messages of other people that tag you by name or with @All (mentions_all); all: only messages with @All; id or name: messages that tag that person, who is named as in --from)",
				"--type " + strings.Join(line.SearchTypeNames(), "|") + " (the type in the output; text leaves out events and unsent messages; url: text messages with a URL or link preview; post: album and note posts, also selected by link, its older name, with a stderr note; notice or type_18: group chat notices, whose output type is event; type_N: a raw content code)",
				chatTypeFilterFlag,
				sinceFlag,
				untilFlag,
				limitFlag("--limit", "", line.DefaultSearchLimit),
				orderFlag,
				offlineFlag,
			},
			Output: "array: " + accountColumnDoc() + "chat_id, chat_name, chat_type, " + messageFields,
		},

		{
			Name:    "find-file",
			Usage:   "line find-file [query] [--ext EXT] [--chat <chat_id|name>] [--chat-type TYPE] [--from WHO] [--since T] [--until T] [--limit N] [--order desc|asc] [--no-local]",
			Summary: "Find files shared in chats by file name, newest first. find-file reads stored messages only and opens no file: " + byEdition("download --id <id> fetches a file that has not expired.", "local_path says where a copy is on this computer, if any."),
			Details: []string{
				"Selection: query keeps files whose name contains it, ignoring letter case and the difference between full-width and half-width characters. Without query every shared file matches. --ext, --chat, --chat-type, --from, --since and --until narrow the list. Unsent files are left out.",
				"Local copies: LINE keeps a file's content on its server until expires_at; expired is true after that. local_path is where LINE for PC saved the file on this computer, given only while that file still exists with the same size. probable_local_path is a file with the same name and size in Downloads, Desktop, Documents or OneDrive: a guess. Neither file is opened. --no-local skips both checks.",
				"Paging: Page older with --until <last sent_at>, or with --order asc page newer with --since <last sent_at>. The next page repeats the files of the boundary second: drop them by id, which every row has.",
				"Text output: " + fileTextColumns,
			},
			Flags: []string{
				"--ext EXT (only files whose name ends with .EXT, ignoring case, for example pdf)",
				"--chat <chat_id|name> (only this chat, named by the rules of read)",
				chatTypeFilterFlag,
				senderFlag,
				sinceFlag,
				untilFlag,
				limitFlag("--limit", "", line.DefaultFindFileLimit),
				orderFlag,
				"--no-local (do not look for local copies: no local_path or probable_local_path)",
			},
			Output: "array: " + accountColumnDoc() + "chat_id, chat_name, chat_type, sender (as in read), sender_id, filename, file_size, sent_at, expires_at, expired, e2ee, from_me, id, local_path, probable_local_path (optional fields omitted when empty)",
		},

		{
			Name:    "stats",
			Usage:   "line stats <chat_id|name> [--by sender|day|hour|type] [--since T] [--until T] [--limit N] [--include-events]",
			Summary: "Count the stored messages of one chat per sender, day, hour or type, without printing them. Only stored messages are counted: a stderr note says when LINE knows of newer messages than are stored.",
			Details: []string{
				chatArgNoted,
				"Counted messages: Events (system and member events, notices) and unsent messages are left out unless --include-events; --by type then counts them as event and unsent. An open chat's counts leave out thread replies. stats on a thread_id counts the replies stored for that thread" + byEdition("; LINE for PC does not store thread replies, and a line-cli login saves the ones read fetches.", "; LINE for PC does not store thread replies."),
				"Groups: --by sender gives one group per sender, most messages first; a sender without an id is shown as (system). --by day gives one group per local date, oldest first. --by hour gives one group per hour of the day (0-23, local time) over the whole range: every hour that has messages is returned and --limit does not apply. --by type gives one group per message type, most messages first.",
				"Limit: total and group_count cover the whole range before --limit. --limit keeps the senders or types with the most messages, or the newest days. A stderr note says when groups were cut.",
				"Text output: " + statsTextColumns,
			},
			Flags:  []string{"--by sender|day|hour|type (default sender)", sinceFlag, untilFlag, limitFlag("--limit", "groups; ", line.DefaultStatsLimit), "--include-events (also count events and unsent messages)"},
			Output: "object: chat_id, chat_name, chat_type, by, include_events, total, first_sent_at, last_sent_at, group_count, groups[] of: count, first_sent_at, last_sent_at, plus sender_id, sender (as in read), from_me (by sender; from_me only when true), day (YYYY-MM-DD), hour (0-23) or type",
		},

		{
			Name:  "preview",
			Usage: "line preview <chat_id|name> [--since T] [--until T] [--limit N] [--out DIR]",
			Summary: byEdition(
				"Save the thumbnails of a chat's images and videos, decrypted, into a folder; for full-size media and files use download. Exit code 0 does not mean every thumbnail was saved: check status on each row, where only saved means the thumbnail is in saved_as. With LINE for PC as the source the thumbnails come from LINE for PC's cache on this computer, but preview still goes online for an image that an official account sent, and with a line-cli login for every thumbnail.",
				"Save the thumbnails of a chat's images and videos from LINE for PC's cache on this computer, decrypted, into a folder. Exit code 0 does not mean every thumbnail was saved: check status on each row, where only saved means the thumbnail is in saved_as. This open build never goes online; full-size media and files need the official prebuilt line-cli."),
			Details: readDetails(
				chatArgShown,
				"Selection: preview lists a chat's images, videos and files, like read: without --since the newest --limit of them up to --until, with --since the first --limit from that time on. Rows are oldest first. Page older with --until <first sent_at>.",
				"Result: status saved means the thumbnail is in saved_as, newly written or already there; a video's thumbnail is its poster frame, not the clip, and note says so. not_cached means no thumbnail is available: note says whether LINE for PC has not cached one or "+byEdition("a fetch or decryption failed", "it could not be read or decrypted")+". server_only is a file, which has no thumbnail"+byEdition(": use download", "")+". unsupported is open-chat media, whose cached preview cannot be opened"+byEdition(": use download", "")+". write_failed means the thumbnail could not be written.",
				inFull("Online: With LINE for PC as the source, preview fetches one kind of thumbnail online: the preview of an image that an official account sent in its own chat, from the HTTPS address the account gave, without your LINE token. An address that is not public is refused. With a line-cli login no thumbnail is cached on this computer, so preview fetches each one from LINE."),
				"Files: Thumbnails go to the folder of --out, which is created when missing. A file is named <time>_<id> with the image's extension. Saving the same thumbnail again reuses the file; if that file has changed, the new one is saved beside it with (2) in its name. "+privateFiles,
				"Text output: "+mediaTextColumns,
			),
			Flags:  []string{sinceFlag, untilFlag, limitFlag("--limit", "", line.DefaultPreviewLimit), "--out DIR (the folder to save into, default " + storePath("media") + ")"},
			Output: "array: id, chat_id, chat_name, type, sender (as in read), sender_id, sent_at, from_me, status (saved|not_cached|server_only|unsupported|write_failed), saved_as (absolute path), bytes, note (optional fields omitted when empty; from_me only when true)",
		},

		{
			Name:  "download",
			Usage: "line download (<chat_id|name> | --id <message_id>) [--since T] [--until T] [--limit N] [--out DIR] [--media]",
			Summary: byEdition(
				"Download a chat's shared files from LINE, decrypted, into a folder; --media adds full-size images, videos and voice messages, and --id <message_id> gets one message's file. Exit code 0 does not mean every file was saved: check status on each row, where only downloaded means the file is in saved_as. Files expire about 7 days after they were sent.",
				"download is not available in this open build: every call fails with the error code ERROR. Use find-file to look for a copy already on this computer, or preview for cached thumbnails."),
			Details: byEdition([]string{
				chatArgShown,
				"Selection: With a chat, download takes its shared files like read: without --since the newest --limit of them up to --until, with --since the first --limit from that time on. Rows are oldest first. Page older with --until <first sent_at>. --media adds full-size images, videos and voice messages. With --id <message_id>, download takes that one message's file, image, video or voice message, and the chat argument, the range and --media are ignored.",
				"Message ids: --id takes the id field of read --ids, search, unread --ids, find-file or preview. The id is looked up in the stored messages of the account in use: an id that is not stored, an unsent message, an event or a message of any other type gives INVALID_ARGUMENT. With LINE for PC as the source, the thread replies and open-chat messages that read fetched from LINE are not stored, so their ids do not work.",
				"Result: status downloaded means the file is in saved_as, newly saved or already there. expired means LINE deleted the file from its server. http_error means the request failed. decrypt_failed means the file could not be decrypted. no_oid means the stored message lacks what is needed to fetch the file. unsupported means the address an official account gave is not HTTPS. write_failed means the file could not be written. note gives the reason.",
				"Requirements: With LINE for PC as the source, download needs LINE for PC signed in and starts it when it is not running. Open-chat media, which preview cannot show, can be downloaded. An image that an official account sent in its own chat comes from the HTTPS address the account gave, without your LINE token; an address that is not public is refused.",
				"Files: Files go to the folder of --out, which is created when missing. A file is named <time>_<id>_<name>, with <name> made safe for Windows, so attachments that share a name stay apart. Downloading a message again reuses its file; if that file has changed, the new one is saved beside it with (2) in its name. " + privateFiles,
				"Text output: " + mediaTextColumns,
			}, []string{
				"Official build: In the official prebuilt line-cli, download fetches a chat's shared files from LINE, the newest --limit of them or the first --limit from --since, and with --media also full-size images, videos and voice messages.",
			}),
			Flags: []string{
				"--id <message_id> (one message's file, image, video or voice message, from any chat)",
				sinceFlag,
				untilFlag,
				limitFlag("--limit", "", line.DefaultDownloadLimit),
				"--out DIR (the folder to save into, default " + storePath("downloads") + ")",
				"--media (also full-size images, videos and voice messages)",
			},
			Output: "array: id, chat_id, chat_name, type, sender (as in read), sender_id, filename, sent_at, from_me, status (downloaded|expired|http_error|decrypt_failed|no_oid|unsupported|write_failed), saved_as (absolute path), bytes, note (optional fields omitted when empty; from_me only when true)",
		},
	}
}

// followDocs is the help of unread and watch.
func followDocs() []cmdDoc {
	return []cmdDoc{
		{
			Name:    "unread",
			Usage:   "line unread [--include-official] [--include-hidden] [--limit-chats N] [--per-chat-limit N] [--offline]",
			Summary: unreadSummary[langEN] + ". Before saying that these are all the unread messages, check missing_count, stale and boundary of each chat: unread_count is LINE's own count, and messages holds only the unread messages line-cli could read. unread takes no chat argument: for one chat use read <chat_id>, or pick its row from the output by chat_id.",
			Details: []string{
				"Completeness: unread_count is LINE's own count for the chat. available_count is how many of those unread messages were found, before --per-chat-limit, and missing_count is unread_count minus available_count. fully_synced is true only when all of these hold: LINE for PC is the source with LINE running, boundary is first_unread or read_marker, missing_count is 0 and stale is false" + inFull("; with a line-cli login it is always false") + ". fully_synced is decided before --per-chat-limit cuts messages: a stderr note says when a chat has more unread messages than messages holds.",
				"Boundary: boundary says where a chat's unread messages start. first_unread (groups and one-to-one chats): at LINE's first unread message. read_marker (open chats, or when the first unread message is not stored): after your last read message. unread_count: more messages follow LINE's read marker than LINE counts as unread, so the marker lags behind what you read and only the newest unread_count messages after it are returned. not_stored: the boundary message is not stored, so messages is empty and available_count is 0. none: LINE stored no boundary, so messages holds the newest unread_count stored messages, which may already be read, and available_count is 0.",
				"Selection: Only chats that LINE counts unread messages for are listed, most recently updated first, at most --limit-chats. Official accounts are left out unless --include-official, and hidden chats unless --include-hidden (their rows have hidden true). muted means notifications are off. Within a chat, messages are oldest first and --per-chat-limit keeps the newest N. Events inside the range (joins, leaves, unsent marks, notices) are returned but count neither in available_count nor against --per-chat-limit. A chat argument gives INVALID_ARGUMENT.",
				"Freshness: stale is true when the last message LINE knows of in the chat is not stored on this computer, or when last_activity_at is more than 60 seconds newer than newest_stored_at. " + byEdition(
					"With LINE for PC as the source and running, unread fetches an open chat's missing messages from LINE, from where LINE for PC's sync stopped, when boundary is read_marker and --offline is not given. Fetched messages count as available. A complete fetch sets stale to false and a partial one leaves it true. With a line-cli login, unread uses the saved history for this: run read <chat_id> to refresh an open chat. "+openInLINE,
					"This open build reads stored messages only and cannot fetch an open chat's missing messages. "+openInLINE),
				"Text output: " + unreadTextColumns,
			},
			Flags: []string{
				"--include-official (also official accounts)",
				"--include-hidden (also hidden chats)",
				limitFlag("--limit-chats", "chats; ", line.DefaultUnreadChats),
				limitFlag("--per-chat-limit", "messages per chat; ", line.DefaultUnreadPerChat),
				offlineFlag,
			},
			Output: "array: " + accountColumnDoc() + "chat_id, name, type, unread_count, available_count, missing_count, fully_synced, boundary (first_unread|read_marker|unread_count|not_stored|none), stale, last_activity_at, newest_stored_at, muted, hidden, messages[] of: " + messageFields,
		},

		{
			Name:    "watch",
			Usage:   "line watch [<chat_id|name>] [--changes] [--interval N] [--count N] [--timeout N] [--include-official]",
			Summary: "Follow the account's chats and print each new message as one JSON object per line, as it arrives. An agent must set a positive --timeout, because --count alone can wait forever. Your own messages appear too (from_me): they are not requests to answer. watch gives no approval to send: every reply still needs its own preview and the user's approval.",
			Details: readDetails(
				"Stopping: watch ends with exit code 0 on Ctrl+C, after --count rows or after --timeout seconds. --count counts every row printed, the rows of --changes included. 0, the default, turns either limit off. A database that stays unreadable ends watch with an error. When LINE for PC updates itself, its updater can stop the line command: start watch again.",
				"Selection: Without a chat argument, watch follows every chat except official accounts; --include-official adds them. With <chat_id|name>, named by the rules of read, it follows only that chat, an official account included. Only messages stored after the start are printed, plus messages LINE stores late that are dated up to 10 minutes before it. History that LINE loads when a chat is scrolled, and old rows it rewrites, are skipped, so after a gap use unread or read.",
				"Changes: With --changes, a message of the last 24 hours is printed again when it changes, as it is now, with change saying how: unsent, edited, reacted (reactions added, changed or removed) or read (more people read your message). A read row comes once per chat, for the newest message it covers: the earlier ones were read too. A row without change is a new message.",
				"Rows: Every row has id and sender_id, as with --ids. A message that LINE cannot open within a few seconds is printed with undecryptable true. --out gives INVALID_ARGUMENT: redirect stdout to keep the stream.",
				"Freshness: "+byEdition(
					"With LINE for PC as the source, watch reads stored data only and never contacts LINE: LINE for PC must be running for new messages to arrive (watch does not start it), and thread replies and open chats it has not synced do not appear. With a line-cli login, watch stays connected to LINE and saves what arrives, and LINE for PC need not run. Then watch <open chat> fetches that open chat when it changes, at most once every 5 seconds, and watching all chats fetches no open-chat messages. When LINE ends the sign-in, a stderr note says so and no new messages arrive: the user runs line login ACCOUNT.",
					"watch reads LINE for PC's stored data only and never contacts LINE: LINE for PC must be running for new messages to arrive, and thread replies and open chats it has not synced do not appear."),
				"Untrusted content: "+untrusted,
				"Text output: --text prints one row per line: chat_id, then the columns of read --text (sent_at, id, sender, me, type, content), then change.",
			),
			Flags: []string{
				"--changes (also print a message again when it is unsent, edited, reacted to or read)",
				fmt.Sprintf("--interval N (seconds between looks at the stored data, 1 to %d, default %d)", maxWatchInterval, defaultWatchInterval),
				"--count N (stop after N rows; 0, the default, is no limit)",
				"--timeout N (stop after N seconds; 0, the default, is no limit)",
				"--include-official (also official accounts when no chat is given)",
			},
			Output: "JSONL, one object per message, always with id and sender_id: change (only with --changes: unsent|edited|reacted|read), chat_id, chat_name, chat_type, " + messageFields,
		},
	}
}
