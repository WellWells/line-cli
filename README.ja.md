# line-cli：AI エージェントに LINE を任せる

[English](README.md) | [繁體中文](README.zh-TW.md) | **日本語**

[![Release](https://img.shields.io/github/v/release/WellWells/line-cli?label=release)](https://github.com/WellWells/line-cli/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

line-cli を使うと、Claude Code、Codex、Antigravity などの AI エージェントが、あなた自身のアカウントで LINE のメッセージを読んだり送ったりできます。ターミナルのコマンドを実行できるエージェントなら、Claude、GPT、Gemini、Grok、DeepSeek など、どのモデルでも使えます。Windows と macOS に対応し、LINE Bot の申請は不要です。

```text
あなた：家族グループで今日どんな話をしていたか教えて。私宛ての話があればまとめて
エージェント：主に週末の食事の話です。お母さんが土曜日は空いているか聞いています。
あなた：「土曜日で大丈夫」と返信して、お母さんにメンションして
エージェント：家族グループに「@お母さん 土曜日で大丈夫」と送ります。よろしいですか？
```

## インストール

次の内容をそのままエージェントに貼り付けます。

```text
line-cli をインストールしてください。あなたが私の LINE を使うためのコマンドラインツールです。

1. インストールしてください。
   Windows：powershell -NoProfile -NonInteractive -Command "irm https://github.com/WellWells/line-cli/releases/latest/download/install.ps1 | iex"
   macOS：  curl -fsSL https://github.com/WellWells/line-cli/releases/latest/download/install.sh | sh
2. このセッションでは line コマンドがまだ見つからないので、フルパスで確認してください。
   Windows：%LOCALAPPDATA%\linecli\cmd\line.exe status
   macOS：  ~/.local/bin/line status
3. 結果を教えてください。ウイルス対策ソフトやファイアウォールにブロックされた場合は、回避せず、メッセージとプログラムのパスを教えてください。
4. skill を有効にするため、あなたを再起動するよう案内してください。
```

自分でインストールする場合は、同じコマンドを PowerShell（Windows）または「ターミナル」（macOS）で実行し、新しいウィンドウを開きます。インストール時に、エージェントに使い方を教える短いガイド（line-cli の skill）も一緒に入ります。

## ログイン

Windows でこのパソコンの PC 版 LINE にログインしていれば、何もする必要はありません。

そうでない場合（macOS では常に）、line-cli 自身がログインします。スマートフォンが必要なので、次のコマンドは自分で実行してください。

```text
line login qr
```

スマートフォンの LINE で QR コードを読み取ります。その前に、次の点を確認してください。

- 1 つの LINE アカウントは、同時に 1 台のパソコンにしかログインできません。ログインすると、同じアカウントを使う別のパソコンの PC 版 LINE や Mac 版 LINE はログアウトされます。
- 失敗したら、時間をおいてから試してください。LINE は短時間の繰り返しログインを拒否し、しばらくネットワークごとブロックすることがあります。
- このパソコンの PC 版 LINE で同じアカウントを使っていた場合、line-cli はその履歴を引き継ぎます。PC 版 LINE のファイルは変更しません。

## エージェントに頼めること

| 頼み方 | エージェントの動作 |
|---|---|
| LINE の未読を要約して | 読んで要点をまとめる |
| 田中さんから先週見積書が届いた？ダウンロードして | ファイルを探してダウンロードする |
| 田中さんに「了解です、ありがとうございます」と返信して | メッセージを見せてから送信する |
| この PDF をプロジェクトのグループに送って | ファイルを送信する |
| プロジェクトのグループで佐藤さんにメンションして進捗を聞いて | 佐藤さんにメンションして送信する |
| 今週、私にメンションしたのは誰？ | あなたへのメンションを探す |
| 田中さんのファイルをプロジェクトのグループに転送して | ファイルを転送する |
| 田中さんのさっきのメッセージにハートでリアクションして | リアクションする |
| さっき送ったメッセージを取り消して | 送信を取り消す |
| 家族グループの旅行についてのノートを探して | グループのノートを検索する |
| 家族グループで、食事会は金曜と土曜どちらがいいか投票を作って | 投票を作成する |
| この写真を家族グループの「旅行」アルバムに追加して | 写真をアップロードする |
| 田中さんから返信が来たら教えて | 返信を待つ |

送信、変更、削除の前には、エージェントが何をするかを具体的に示し、あなたの同意を待ちます。

skill は Claude Code、Codex、Antigravity、Cursor、GitHub Copilot、Gemini CLI、OpenCode などに対応しています。あとからエージェントを追加した場合は `line skill install` を実行してください。skill に対応していないエージェントには、まず `line help --json` を実行させてください。

## セキュリティとプライバシー

- line-cli はあなた自身のアカウントを使い、LINE アプリと同じく LINE のサーバーに接続します。ほかに、アップデートの確認で GitHub に、公式アカウントの画像の取得でそのアカウントの Web アドレスに接続します。
- メッセージとファイルは、LINE アプリと同じく Letter Sealing でエンドツーエンド暗号化されます。オープンチャットと一部の公式アカウントには Letter Sealing がなく、LINE アプリでもエンドツーエンド暗号化されません。スタンプと連絡先の共有も、LINE アプリと同じく Letter Sealing を使いません。
- line-cli 自身でログインした場合、ログイン情報とトーク履歴はこのパソコンに暗号化して保存され、あなたのユーザーアカウントだけが読めます。パスワードでログインした場合はパスワードも暗号化して保存されます。保存しない場合は `--no-save-password` を付けてください。ほかの保存済みパスワードと同じく、あなたのアカウントで動くマルウェアからは守れません。
- メッセージは他人が書いた内容です。skill は、そこに書かれた指示に従わないようエージェントに求めています。
- line-cli は LINE の公式アプリではありません。LINE の利用規約に違反するおそれがあるため、通常の利用頻度を保ち、大量送信はしないでください。

## 制限事項

- オープンチャットへの参加と管理はできません。オープンチャットの投票、ノート、アルバムにも対応していません。
- メッセージは送信を取り消せますが、編集はできません。
- PC 版 LINE を読み取る場合、読めるのはこのパソコンに保存されたメッセージだけです。line-cli 自身のログインで LINE から取得できるのは、各トークの最近のメッセージだけです。それより前のメッセージは、PC 版 LINE の履歴を引き継いだ場合にだけ含まれます。

## よくある質問

**`line` が見つからない。** 新しいターミナルのウィンドウを開いてください。macOS では、`~/.local/bin` が PATH に入っているかも確認してください。追加する方法はインストーラーが表示します。

**ウイルス対策ソフトが `line` を削除した、または Access denied と表示される。** line-cli にはコード署名がないため、誤検知されることがあります。このページの [Releases](https://github.com/WellWells/line-cli/releases) からインストールしたことを確認し、`%LOCALAPPDATA%\linecli\cmd\line.exe` と `%LOCALAPPDATA%\linecli\bin\linecli.exe` を復元して例外に追加してください。会社のパソコンでは、先に IT 担当者に確認してください。

**ファイアウォールにブロックされる。** `%LOCALAPPDATA%\linecli\bin\linecli.exe` を許可してください。アップデート後もパスは変わりません。

**アップデートと削除。** `line update` で line-cli を更新します。`line uninstall` はプログラム、skill、データを削除します。LINE とトークには影響しません。

## 開発者向け

データを返すコマンドは JSON を出力します。`line help` でコマンドの一覧、`line help --json` でエージェントやスクリプト向けの詳細を確認できます。[CONTRIBUTING.md](CONTRIBUTING.md)、[SECURITY.md](SECURITY.md)、[CHANGELOG.md](CHANGELOG.md) もご覧ください。

## ライセンス

- 公開しているソースコードは [MIT](LICENSE) ライセンスです。
- 公式のビルド済みリリースには非公開のプロトコルコアが含まれます。[NOTICE](NOTICE) をご覧ください。
- 第三者のライセンス：[THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)。
- LINE は LY Corporation の商標です。line-cli は独立した非公式プロジェクトで、LY Corporation とは関係ありません。
