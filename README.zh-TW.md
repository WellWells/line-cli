# line-cli：Windows 版 LINE 指令列工具

[English](README.md) | **繁體中文** | [日本語](README.ja.md)

[![Release](https://img.shields.io/github/v/release/WellWells/line-cli?label=release)](https://github.com/WellWells/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

在 Windows 上用指令或 AI agent（Claude Code、Codex 等）操作自己的 LINE：讀訊息、搜尋、傳訊息和檔案、標記成員、按表情回應、收回訊息，也能讀取或新增群組的記事本、相簿和投票。

不需要申請 LINE Bot。只要這台電腦的 LINE 電腦版已經登入，就能直接使用；沒有的話，也能用手機 LINE 讓 line-cli 自己登入（見[登入](#登入)）。

[安裝](#安裝) · [登入](#登入) · [搭配 Claude Code 或 Codex](#搭配-claude-code-或-codex) · [手動操作](#手動操作) · [常見問題](#常見問題) · [安全與隱私](#安全與隱私)

```text
你：幫我看 Family 群組今天在聊什麼，有人找我的話整理給我
Claude：（用 line read 讀訊息後）今天主要在討論週末聚餐，媽媽問你週六有沒有空……
你：幫我回「週六可以」，並標記媽媽
Claude：我會傳這則訊息到 Family，可以嗎？
```

## 安裝

開始前，請先確認：

- 電腦是 Windows 10 或 11（x64），或是 macOS（見[在 macOS 安裝](#在-macos-安裝)）。
- 這台電腦的 LINE 電腦版已經登入；或是手機有 LINE，可以[讓 line-cli 自己登入](#登入)。

Windows 從下面兩種方法選一種。已經在用 Claude Code 或 Codex，建議用方法一。

### 方法一：請 AI agent 幫你安裝

把下面整段貼給 Claude Code 或 Codex：

```text
請幫我安裝 line-cli，這是在 Windows 上操作電腦版 LINE 的指令工具。

1. 執行這行安裝：
   powershell -NoProfile -NonInteractive -Command "irm https://github.com/WellWells/line-cli/releases/latest/download/install.ps1 | iex"
2. 這個工作階段還找不到 line 指令，所以用完整路徑確認安裝成功：
   %LOCALAPPDATA%\linecli\cmd\line.exe status
3. 告訴我安裝結果，以及 line_running 是 true 還是 false。
4. 如果被防毒軟體或防火牆擋下，不要繞過，把訊息和要放行的程式路徑告訴我。
5. 最後提醒我關掉你，開一個新的終端機再啟動，skill 才會生效。
```

agent 要執行指令時可能會先問你，請選允許。這個方法不會跳出勾選清單，skill 會裝給這台電腦上找得到的 agent。

### 方法二：自己用 PowerShell 安裝

**1. 打開 PowerShell**

按鍵盤上的 Windows 鍵，輸入 `powershell`，再按 Enter。會開啟一個可以打字的視窗，不需要選「以系統管理員身分執行」。

**2. 貼上安裝指令**

複製下面這行，到視窗裡按 Ctrl+V 或滑鼠右鍵貼上，再按 Enter：

```powershell
irm https://github.com/WellWells/line-cli/releases/latest/download/install.ps1 | iex
```

**3. 選擇要裝 skill 的 AI agent**

如果跳出清單，這台電腦上有的 agent 已預先勾選。按 Enter，確認摘要後再按一次 Enter。沒有在用 AI agent 的話，按 Esc 略過。

**4. 關掉視窗，再開一個新的 PowerShell**

新開的視窗才找得到 `line` 指令。在新視窗輸入：

```powershell
line status
```

看到 `"line_running": true` 和 `newest_message_at`（最新訊息的時間），代表安裝成功。如果 `line_running` 是 `false`，代表 LINE 沒有開著，資料會停在最後一次同步的時間，請打開 LINE。

第一次使用時，line-cli 會自動取得資料庫金鑰，大約要幾秒鐘，不需要其他設定。如果這台電腦沒有 LINE 電腦版，`line status` 會失敗：請執行 `line login`，照它的說明操作。

### 在 macOS 安裝

Mac 上 line-cli 只能[自己登入](#macos)。打開「終端機」，執行：

```sh
curl -fsSL https://github.com/WellWells/line-cli/releases/latest/download/install.sh | sh
```

程式會裝到 `~/.local/bin`；如果這個資料夾不在 PATH，安裝程式會告訴你怎麼加入。接著用 `line login qr` 登入。

### 更新

要更新就執行 `line update`：它會顯示最新版本，並詢問是否現在更新（加 `-y` 不詢問、直接更新）。再執行一次安裝指令也能更新。每天第一次使用時也會自動檢查，有新版會提示。

## 登入

line-cli 有兩種方式讀取你的 LINE：

| | `line login pc` | `line login qr`／`line login <email>` |
|---|---|---|
| 做法 | 讀取這台電腦已登入的 LINE 電腦版 | line-cli 自己登入，在你的帳號裡算一台新裝置 |
| LINE 電腦版 | 需要。傳送和接收新訊息時要開著 | 不需要 |
| 讀得到的訊息 | 電腦版存下來的訊息 | 每個聊天最近的訊息，以及之後的新訊息 |

執行 `line login` 可以看目前用的是哪一種。電腦版已經登入的話，不用做任何設定。

讓 line-cli 自己登入：

```powershell
line login qr                # 用手機 LINE 掃描 QR 碼
line login you@example.com   # 輸入密碼，再到手機輸入 PIN
```

- 同一個 LINE 帳號同時只能在一台電腦登入。讓 line-cli 登入後，另一台電腦上使用同一帳號的 LINE 電腦版、Mac 版或 line-cli 會被登出。
- 用 email 登入時，line-cli 會保存密碼（只有你的 Windows 帳號能讀），登入失效時自動重新登入。如果這台電腦的 LINE 電腦版也登入同一個帳號，兩邊會一直互相登出：用 `line accounts relogin N off` 讓 line-cli 不再自動重新登入。
- 登入要用到手機，AI agent 不會自己執行，會請你執行。

### 多個帳號

每登入一次就多一個帳號。line-cli 會全部保存（加密，只有你的 Windows 帳號能讀），一次使用其中一個：

```powershell
line accounts --text   # 列出帳號，* 是使用中的帳號
line switch 2          # 改用第 2 個帳號
line switch pc         # 改回 LINE 電腦版
line logout 3          # 登出第 3 個帳號；會先確認，並詢問是否保留它在這台電腦的聊天紀錄
line chats --account 2 # 只有這個指令用第 2 個帳號；--account all 讀取全部帳號
```

切換不會登出任何帳號，切回來不需要手機。`line login pc` 和 `line login ide` 等同 `line switch pc`。

`line login qr`、`line login <email>` 和投票需要官方完整版 1.4.0 以上。

### macOS

macOS 不支援 `line login pc` 和 `line login ide`，因為 line-cli 在 macOS 上無法從 LINE 應用程式取得憑證。請用 `line login qr` 或 `line login <email>` 登入。保存的登入資料會以 macOS 登入鑰匙圈中的金鑰加密。

## 搭配 Claude Code 或 Codex

skill 是給 AI agent 看的使用說明。裝好後，你只要用平常的話交代，agent 就知道要用 `line` 指令。

### 1. 確認 skill 裝好了

[安裝](#安裝)時就會一起裝好 skill，不需要另外設定。

如果當時略過了，或是之後才裝 agent，打開 PowerShell 執行：

```powershell
line skill install
```

會跳出下面的清單，這台電腦上有的 agent 已預先勾選。方向鍵移動，空白鍵勾選，Enter 確認：

```text
安裝 line-cli skill：選擇要學會使用 line 的 AI agent。

  [*] 共用資料夾   ~\.agents\skills         固定安裝
      Codex、Cursor、GitHub Copilot、Gemini CLI、OpenCode 等 agent 都讀這裡
      （已偵測到：Codex）
> [x] Claude Code  ~\.claude\skills         已偵測到
  [x] Antigravity  ~\.gemini\config\skills  已偵測到

方向鍵 移動，空白鍵 勾選，A 全選，Enter 下一步，Esc 略過。
```

| Agent | skill 位置 |
|---|---|
| Claude Code | `~\.claude\skills\line-cli` |
| Codex、Cursor、GitHub Copilot、Gemini CLI、OpenCode | `~\.agents\skills\line-cli` |
| Antigravity | `~\.gemini\config\skills\line-cli` |

更新 line-cli 時，skill 會一起更新。

### 2. 開始使用

打開新的 PowerShell，輸入 `claude` 或 `codex` 啟動 agent（用桌面版的話，把程式完整關掉再打開），接著直接說你要做什麼。在任何資料夾都可以：

| 你可以這樣說 | agent 會做的事 |
|---|---|
| 我有哪些未讀的 LINE？幫我摘要 | 讀未讀訊息，整理重點 |
| 小明上週有傳報價單給我嗎？幫我下載 | 搜尋檔案並下載 |
| 整理 Family 群組這個月的重要決定 | 讀取並摘要群組訊息 |
| 回小明「收到，謝謝」 | 先讓你確認，再傳送 |
| 在專案群組標記阿志，問他進度 | 用 `@阿志` 標記他並傳送 |
| 對小明剛才那則訊息按愛心 | 按表情回應 |
| 把我剛才傳錯的那則收回 | 收回你自己的訊息 |
| Family 群組記事本裡關於旅行寫了什麼？ | 用 `line notes` 讀群組記事本 |
| Family 群組的投票誰投了什麼？ | 用 `line polls` 讀投票結果 |
| 等小明回覆，有回覆就告訴我 | 用 `line watch` 等新訊息 |

傳訊息、按表情或變更群組記事本、相簿和投票前，agent 會先讓你確認。刪除時會顯示要移除的訊息、記事、留言、照片、整本相簿或投票。群組記事本和相簿需要官方完整版 1.3.0 以上。

聊天內容是別人寫的文字，agent 不會把訊息裡的話當成指令。

## 手動操作

不用 AI agent 也可以直接下指令。下面的 `小明` 可以換成聊天室名稱，名稱重複時改用 `chat_id`，用 `line chats 小明` 查詢。

### 常用指令

| 想做什麼 | 指令 |
|---|---|
| 看最近的聊天室 | `line chats --limit 10` |
| 看未讀訊息 | `line unread` |
| 讀最新 20 則訊息 | `line read 小明 --limit 20` |
| 讀某段時間的訊息 | `line read 小明 --since 2026-10-01 --until 2026-10-31` |
| 搜尋訊息 | `line search "會議 時間" --since 2026-10-01` |
| 查某人說過什麼 | `line search --from "小明" --since 2026-10-01` |
| 找分享過的檔案 | `line find-file "報價" --ext pdf` |
| 看群組成員 | `line members Family` |
| 統計誰講最多話 | `line stats Family --by sender` |
| 讀群組記事本 | `line notes Family --comments 5` |
| 看群組相簿 | `line albums Family` |
| 看群組投票和結果 | `line polls Family` |
| 查看或變更 line-cli 的登入方式 | `line login` |
| 列出或切換帳號 | `line accounts`、`line switch 2` |
| 傳訊息 | `line send --to 小明 --message "晚點到" -y` |
| 傳檔案或照片 | `line send --to 小明 --file C:\docs\report.pdf -y` |
| 即時看新訊息 | `line watch` |
| 更新到最新版本 | `line update` |

在終端機加 `--human`，可以讀對話與搜尋結果、看各聊天室的未讀數，或查訊息最後更新的時間。`line search -h` 可查搜尋用法。知道參數就直接執行查詢。

```powershell
line read 小明 --limit 20 --text
line search 會議 --chat 讀書會 --human
```

### 傳訊息

`-y` 是確定送出。想先看會送出什麼，把 `-y` 換成 `--dry-run`，不會送出：

```powershell
line send --to 小明 --message "晚點到" --dry-run
line send --to 小明 --message "晚點到" -y
```

訊息包含雙引號或很長時，先存成 UTF-8 檔案再傳，這在 PowerShell 裡最穩定：

```powershell
Set-Content -Encoding UTF8 -Path reply.txt -Value "訊息內容"
line send --to 小明 --message-file reply.txt -y
```

### 回覆某則訊息

先用 `--ids` 找到訊息 id，再用 `--reply-to` 回覆，效果和 LINE 的「回覆」相同：

```powershell
line read 小明 --ids --limit 5
line send --to 小明 --message "好的" --reply-to 639305953766277172 -y
```

### 在群組標記成員

文字裡寫 `@名字`，再用 `--mention` 指定是誰。對方會收到通知。

```powershell
line members 專案群組
line send --to 專案群組 --message "@阿志 進度如何？" --mention 阿志 -y
```

| 情況 | 寫法 |
|---|---|
| 標記多人 | `--message "@阿志 @小美 開會" --mention 阿志 --mention 小美` |
| 文字裡的稱呼和本機名字不同 | `--message "@老闆 看一下" --mention 老闆=<成員 id>` |
| 標記所有人 | `--message "@All 開會" --mention-all` |

名字後面要接空白或標點，例如 `@阿志 你好`，不能寫成 `@阿志你好`。

標記和回覆可以同時使用：標記是通知某個人，回覆是引用某則訊息。

### 按表情回應

可用的表情有 `nice`、`love`、`fun`、`amazing`、`sad`、`omg`：

```powershell
line read 小明 --ids --limit 5
line react --to 小明 --id 639305953766277172 --reaction love -y
```

再按一次會換成新的表情。要收回回應：

```powershell
line react --to 小明 --id 639305953766277172 --remove -y
```

### 收回訊息

只能收回自己的訊息，收回後無法復原，對方也可能已經看過：

```powershell
line unsend --to 小明 --id 639305953766277172 -y
```

line-cli 不設時間限制，還能不能收回由 LINE 決定。超過 LINE 的期限時會回傳失敗。

### 傳檔案、照片和影片

```powershell
line send --to 小明 --file C:\docs\report.pdf --file C:\photos\trip.jpg -y
```

- 每個檔案各送一則訊息，一次最多 50 個。每個檔案和每天的總量上限都是 1 GB（LINE 的限制）。
- JPEG、PNG、GIF 會以照片送出（會動的 GIF 在聊天裡直接播放），H.264 編碼的 MP4 會以可直接播放的影片送出，其他格式以檔案送出。
- 想全部以檔案送出，加 `--as-file`。
- 想把錄音以可在聊天裡直接播放的語音訊息送出，加 `--as-voice`。檔案必須是 `.m4a` 格式的 AAC 音訊，和 LINE 錄的語音相同；其他格式請先轉檔，例如 `ffmpeg -i in.mp3 -c:a aac out.m4a`。
- `.exe` 這類程式 LINE 不允許傳送，請先壓成 ZIP。
- JPEG 會和 LINE App 一樣先去除拍攝位置（GPS），電腦上的原檔不會改變。
- LINE 伺服器上的檔案保留 7 天。

### 下載檔案

```powershell
line find-file "報價" --ext pdf
line download --id 639305953766277172
line download 小明 --since 2026-10-01 --media
```

檔案預設存到 `%LOCALAPPDATA%\linecli\downloads`，用 `--out 資料夾` 可以改位置。`--media` 會一併下載原圖、影片和語音。

### 即時看新訊息

```powershell
line watch                  # 所有聊天，按 Ctrl+C 結束
line watch 小明             # 只看一個聊天
line watch --timeout 300    # 看 5 分鐘後結束
line watch --count 1        # 收到一則就結束
```

每則訊息印成一行 JSON，包含你自己傳的訊息（`from_me`）。官方帳號預設不顯示，需要時加 `--include-official`。LINE 要開著才會有新訊息。

### 給程式使用

資料指令預設輸出 JSON，提示寫到 stderr。`watch` 每收到一筆事件就輸出一行 JSON。

```powershell
line chats Family
line read <chat_id> --limit 100 --out messages.jsonl --jsonl
line watch --jsonl > events.jsonl
line search 會議 --fields id,sent_at,sender,content
```

- `read`、`search`、`chats`、`contacts`、`members` 可用 `--fields` 選擇 JSON 欄位。完整清單在 `line help <指令> --json` 的 `fields`。
- 失敗時輸出 `{"error": "代碼", "message": "說明"}`，結束碼是 1。
- `sent: true` 代表 LINE 已經收下，即使 `verified: false` 也不要重送。
- 腳本裡請用 `chat_id`，名稱可能會改變或重複。

完整的參數和欄位：

```powershell
line help                  # 所有指令
line read --help           # 單一指令
line help read --json      # 給程式或 agent 的完整說明
line help errors --json    # 所有錯誤碼
```

## 常見問題

### 輸入 `line` 後顯示無法辨識

關掉 PowerShell 視窗，再開一個新的。安裝完成後，要新開的視窗才找得到 `line` 指令。還是不行，就再執行一次安裝指令。

### 裝好後 `line` 指令不見了，或顯示 Access denied

line-cli 沒有程式碼簽章，又要讀取執行中的 LINE，防毒軟體可能誤判。

1. 確認你是從本專案的 [Releases](https://github.com/WellWells/line-cli/releases) 安裝。
2. 在防毒軟體的隔離區還原下面兩個程式，並加入例外：
   - `%LOCALAPPDATA%\linecli\cmd\line.exe`
   - `%LOCALAPPDATA%\linecli\bin\linecli.exe`
3. 重新執行安裝指令。

公司管理的電腦請先詢問 IT，不要自行加入例外。

### 傳送失敗，說 Windows 擋下了連線

防火牆不允許程式連網。請放行 `%LOCALAPPDATA%\linecli\bin\linecli.exe`。`line.exe` 不會連網，不必放行。更新後路徑不變，規則可以沿用。

### 顯示 `E2EE_KEY_MISSING`

本機還沒有對方的加密金鑰。在 LINE 打開一次這個聊天，再試一次。

### 顯示 `DUPLICATE_SEND`

10 分鐘內已經傳過相同內容到同一個聊天。確定要重傳時，加 `--allow-duplicate`。

### 顯示 `SEND_UNCERTAIN`

訊息可能已經送達。先用 `line read <聊天> --limit 5` 確認，不要直接重送。

### LINE 沒開可以用嗎？

用 `line login` 讓 line-cli 自己登入時，完全不需要 LINE 電腦版。否則可以讀到最後一次同步的資料；傳送和下載時，line-cli 會自動啟動 LINE，最多等一分鐘。不想讓它自動啟動，設定環境變數 `LINECLI_NO_AUTOSTART=1`。

### `line` 指令突然沒有輸出就結束

LINE 更新時，它的更新程式會結束所有名為 `LINE.exe` 的程式，`line` 也可能被一起結束。重新執行即可。

## 安全與隱私

line-cli 使用你自己的 LINE 帳號。群組記事本和相簿存放在 LINE 伺服器。

- 本機聊天資料庫只在記憶體中解密，讀取時保留硬碟上的原始資料庫。
- 用 `line login` 登入時，每個帳號的登入資料和 line-cli 保存的聊天紀錄都加密存在 `%LOCALAPPDATA%\linecli`，只有你的 Windows 帳號能讀（macOS 存在 `~/Library/Application Support/linecli`，金鑰在登入鑰匙圈）。`line logout` 會在 LINE 伺服器登出該帳號並刪除登入資料；聊天紀錄可選擇保留（`--keep-history`：仍可閱讀，再次登入後接續）或一併刪除（`--delete-history`）。
- `line send` 用 LINE 的 Letter Sealing 加密聊天訊息和檔案。照片和影片的預覽圖與原檔使用同一把金鑰，若要當成檔案傳送，可加 `--as-file`。
- 只會連到 LINE 的伺服器和 GitHub，不會把資料傳給第三方。連到 GitHub 只是檢查新版本，設定 `LINECLI_NO_UPDATE_NOTIFIER=1` 可關閉。
- 下載的檔案和 `--out` 的輸出是私人資料，請不要放進 git repo、雲端同步或共用資料夾。
- 非官方用戶端可能違反 LINE 的使用條款，帳號可能被限制或停權。請維持一般使用頻率，不要大量發送。

## 限制

- 支援 Windows 和 macOS。macOS 上 line-cli 只能自己登入，不能讀取 Mac 版 LINE。
- 只能傳送到 1 對 1 聊天和群組，不能傳送到社群。還不能傳貼圖。
- 沒有使用 Letter Sealing 的聊天，例如許多官方帳號，文字會和 LINE app 一樣不加密傳送，也無法傳送檔案。
- 使用 LINE 電腦版時，只讀得到這台電腦存下來的訊息；某個聊天沒有同步時，在 LINE 打開它再試一次。line-cli 自己登入時，每個聊天從最新的訊息開始保存。
- 社群討論串的回覆只能用 `read` 讀取。
- 社群裡的圖片、影片和語音無法下載。
- LINE 伺服器上的檔案大約 7 天後過期。

## 解除安裝

```powershell
line uninstall
```

確認後會刪除 line-cli、PATH 上的項目、AI agent 的 skill，以及 `%LOCALAPPDATA%\linecli` 裡的金鑰快取、紀錄和下載的檔案，並檢查沒有殘留。macOS 上會刪除 `~/.local/bin/line`、`~/Library/Application Support/linecli` 和登入鑰匙圈中的金鑰。LINE 和 LINE 的聊天資料不受影響。

只想移除 skill，請用 `line skill uninstall`。

## 參與開發

開發方式見 [CONTRIBUTING.md](CONTRIBUTING.md)，回報安全問題見 [SECURITY.md](SECURITY.md)，更新內容見 [CHANGELOG.md](CHANGELOG.md)。

## 授權

- 公開的原始碼以 [MIT](LICENSE) 授權。
- 官方預編譯版包含不開源的協定核心，條款見 [NOTICE](NOTICE)。
- 第三方軟體的授權見 [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)。
- LINE 是 LY Corporation 的商標。line-cli 是獨立的非官方專案，與 LY Corporation 沒有關聯。請自行確保使用方式符合 LINE 的使用條款。
