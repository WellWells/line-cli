# line-cli：讓 AI agent 幫你用 LINE

[English](README.md) | **繁體中文** | [日本語](README.ja.md)

[![Release](https://img.shields.io/github/v/release/WellWells/line-cli?label=release)](https://github.com/WellWells/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

line-cli 讓 Claude Code、Codex、Antigravity 這類 AI agent 用你自己的帳號讀取和傳送 LINE 訊息。只要 agent 能執行終端機指令就能用，不限模型：Claude、GPT、Gemini、Grok、DeepSeek 等都可以。支援 Windows 和 macOS，不需要申請 LINE Bot。

```text
你：幫我看 Family 群組今天在聊什麼，有人找我的話整理給我
Agent：主要在討論週末聚餐，媽媽問你週六有沒有空。
你：幫我回「週六可以」，並標記媽媽
Agent：我會傳這則訊息到 Family：「@媽媽 週六可以」，可以嗎？
```

## 安裝

把下面整段貼給你的 agent：

```text
請幫我安裝 line-cli，這是讓你使用我的 LINE 的指令工具。

1. 執行安裝：
   Windows：powershell -NoProfile -NonInteractive -Command "irm https://github.com/WellWells/line-cli/releases/latest/download/install.ps1 | iex"
   macOS：  curl -fsSL https://github.com/WellWells/line-cli/releases/latest/download/install.sh | sh
2. 這個工作階段還找不到 line 指令，所以用完整路徑確認：
   Windows：%LOCALAPPDATA%\linecli\cmd\line.exe status
   macOS：  ~/.local/bin/line status
3. 告訴我結果。如果被防毒軟體或防火牆擋下，不要繞過，把訊息和程式路徑告訴我。
4. 提醒我重新啟動你，skill 才會生效。
```

想自己安裝的話，在 PowerShell（Windows）或「終端機」（macOS）執行同一行指令，再開一個新視窗即可。安裝時會一併裝好 line-cli 的 skill，這是教 agent 使用 line-cli 的簡短說明。

## 登入

Windows 上，如果這台電腦的 LINE 電腦版已經登入，就不用做任何事。

沒有的話（macOS 一律如此），line-cli 會自己登入。登入要用到手機，請自己執行：

```text
line login qr
```

用手機 LINE 掃描 QR 碼。掃描前請先知道：

- 同一個 LINE 帳號同時只能在一台電腦登入。登入後，其他電腦上使用這個帳號的 LINE 電腦版或 Mac 版會被登出。
- 登入失敗時請隔一段時間再試。LINE 會拒絕短時間內重複登入，也可能暫時封鎖你的網路。
- 這台電腦的 LINE 電腦版用過同一個帳號時，line-cli 會沿用它的歷史，不會更動電腦版的檔案。

## 可以請 agent 做什麼

| 你說 | agent 會 |
|---|---|
| 我有哪些未讀的 LINE？幫我摘要 | 讀取並整理重點 |
| 小明上週有傳報價單給我嗎？幫我下載 | 找到檔案並下載 |
| 回小明「收到，謝謝」 | 先給你看訊息，再傳送 |
| 把這份 PDF 傳到專案群組 | 傳送檔案 |
| 在專案群組標記阿志，問他進度 | 傳送標記阿志的訊息 |
| 這週有誰標記我？ | 找出標記你的訊息 |
| 把小明的檔案轉傳到專案群組 | 轉傳檔案 |
| 對小明剛才那則訊息按愛心 | 按表情回應 |
| 把我剛才傳的那則收回 | 收回訊息 |
| 找出 Family 群組裡關於旅行的記事 | 搜尋群組記事本 |
| 在 Family 群組發起投票：聚餐要週五還是週六？ | 建立投票 |
| 把這幾張照片加到 Family 群組的「旅行」相簿 | 上傳照片 |
| 小明回覆時告訴我 | 等待回覆 |

傳送、變更或刪除任何東西之前，agent 都會先讓你看清楚要做什麼，等你同意才執行。

skill 支援 Claude Code、Codex、Antigravity、Cursor、GitHub Copilot、Gemini CLI、OpenCode 等 agent。之後才裝的 agent，執行 `line skill install` 即可。不支援 skill 的 agent，可以先讓它執行 `line help --json`。

## 安全與隱私

- line-cli 使用你自己的帳號，和 LINE App 一樣連到 LINE 的伺服器。另外會到 GitHub 檢查更新，官方帳號的圖片則從該帳號自己的網址下載。
- 訊息和檔案和 LINE App 一樣，以 Letter Sealing 端對端加密。社群和部分官方帳號沒有 Letter Sealing，訊息不會端對端加密，在 LINE App 裡也是如此。貼圖和分享的聯絡資訊也和 LINE App 一樣不經 Letter Sealing。
- line-cli 自己登入時，登入資料和聊天紀錄都加密存在這台電腦，只有你的使用者帳號能讀取。用密碼登入時，密碼也會加密保存；不想保存就加上 `--no-save-password`。和其他保存的密碼一樣，電腦中毒時無法防止惡意程式用你的帳號讀取。
- 訊息是別人寫的內容。skill 會要求 agent 不要照著訊息裡的指示做事。
- line-cli 不是 LINE 官方 App，使用時可能違反 LINE 的使用條款。請維持一般使用頻率，不要大量發送。

## 限制

- 不能加入或管理社群，也不支援社群的投票、記事本和相簿。
- 訊息可以收回，不能編輯。
- 讀取 LINE 電腦版時，只讀得到它存在這台電腦的訊息。line-cli 自己登入時，只能從 LINE 取得每個聊天室最近的訊息；沿用 LINE 電腦版的歷史時，才會有更早的訊息。

## 常見問題

**找不到 `line` 指令。** 開一個新的終端機視窗。macOS 還要確認 `~/.local/bin` 在 PATH 裡，安裝程式會說明怎麼加入。

**防毒軟體刪除了 `line`，或顯示 Access denied。** line-cli 沒有程式碼簽章，可能被誤判。確認是從本頁的 [Releases](https://github.com/WellWells/line-cli/releases) 安裝後，還原 `%LOCALAPPDATA%\linecli\cmd\line.exe` 和 `%LOCALAPPDATA%\linecli\bin\linecli.exe`，並加入例外。公司的電腦請先詢問 IT。

**被防火牆擋下。** 放行 `%LOCALAPPDATA%\linecli\bin\linecli.exe`。更新後路徑不變。

**更新或移除。** `line update` 更新 line-cli。`line uninstall` 會移除程式、skill 和它的資料，LINE 和你的聊天紀錄不受影響。

## 開發者

會回傳資料的指令都輸出 JSON。`line help` 列出所有指令，`line help --json` 是給 agent 和腳本的完整說明。另見 [CONTRIBUTING.md](CONTRIBUTING.md)、[SECURITY.md](SECURITY.md) 和 [CHANGELOG.md](CHANGELOG.md)。

## 授權

- 公開的原始碼以 [MIT](LICENSE) 授權。
- 官方預編譯版包含不開源的協定核心，見 [NOTICE](NOTICE)。
- 第三方軟體授權：[THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)。
- LINE 是 LY Corporation 的商標。line-cli 是獨立的非官方專案，與 LY Corporation 沒有關聯。
