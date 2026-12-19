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

Claude Code や Codex など、お使いのエージェントを開き、以下の内容をすべてチャット欄に貼り付けて送信してください。GitHub の Issue には投稿しないでください。

```text
line-cli をインストールしてください。あなたが私の LINE を使うためのコマンドラインツールです。

1. インストールしてください。
   Windows：powershell -NoProfile -NonInteractive -Command "irm https://github.com/WellWells/line-cli/releases/latest/download/install.ps1 | iex"
   macOS：  curl -fsSL https://github.com/WellWells/line-cli/releases/latest/download/install.sh | sh
2. このセッションでは line コマンドがまだ見つからないので、フルパスで確認してください。
   Windows：%LOCALAPPDATA%\linecli\cmd\line.exe status
   macOS：  ~/.local/bin/line status
3. 結果を教えてください。まだ LINE にログインしていなくても、インストールの失敗ではありません。ログインは自分で行います。ウイルス対策ソフトやファイアウォールにブロックされた場合は、回避せず、メッセージとプログラムのパスを教えてください。
4. skill を有効にするため、あなたを再起動するよう案内してください。
```

インストールが終わったら、エージェントを一度閉じて開き直します。一緒に入った line-cli の使い方ガイド（skill）が読み込まれます。

自分でインストールする場合は、手順 1 のコマンドを PowerShell（Windows）または「ターミナル」（macOS）で実行し、新しいウィンドウを開きます。

## 自分の LINE アカウントでログインする

普段使っている個人の LINE アカウントをそのまま使えます。別のアカウントを作る必要はありません。

Windows で、このパソコンの PC 版 LINE にログインしていれば、ログインは不要です。次の節に進んでください。

Mac の場合や、PC 版 LINE にログインしていない場合は、スマートフォンを使ってログインします。**ログインすると、今お使いのパソコンを含め、すべてのパソコンで同じアカウントの PC 版・Mac 版 LINE からログアウトします。** ほかのパソコンの line-cli からもログアウトします。スマートフォンの LINE には影響しません。

1. Windows では PowerShell、Mac では「ターミナル」を開きます。
2. 次のコマンドを入力して Enter を押します。

   ```text
   line login qr
   ```

3. 画面の QR コードをスマートフォンの LINE で読み取ります。
4. PIN コードが表示されたら、スマートフォンの LINE に入力します。

QR コードを読み取れない場合は、`line login you@example.com` の `you@example.com` を LINE に登録したメールアドレスに置き換えて実行し、画面の案内に従ってパスワードを入力してください。

失敗したら、時間をおいてから試してください。短い時間に何度も試すと、LINE にしばらくログインできなくなります。

## コマンドを試してみる

普段はコマンドを覚えなくても、[エージェントに頼めば](#エージェントに頼めること)代わりに実行してくれます。自分で試してみたい場合は、Windows では PowerShell、Mac では「ターミナル」で以下のコマンドを実行してください。

未読メッセージを見る：

```text
line unread --human
```

トークを読む（`家族` は自分のトーク名に置き換えます）：

```text
line read "家族" --human
```

「食事会」を含むメッセージを探す：

```text
line search "食事会" --human
```

どのコマンドも、メッセージを既読にしません。

メッセージを送る前に、送り先と内容を確認します。この段階では送信されません。

```text
line send --to "家族" --message "土曜日で大丈夫" --dry-run
```

問題がなければ、最後の `--dry-run` を `-y` に変えてもう一度実行すると、送信されます。

## エージェントに頼めること

エージェントのチャット欄に戻り、してほしいことをそのまま伝えます。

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

line-cli の使い方ガイドは、送信、変更、削除の前に内容を見せて同意を待つよう、エージェントに求めています。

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

**あとから入れたエージェントで LINE を使えない。** `line skill install` を実行し、エージェントを開き直してください。Claude Code、Codex、Antigravity、Cursor、GitHub Copilot、Gemini CLI、OpenCode などに対応しています。skill に対応していないエージェントには、まず `line help --json` を実行させてください。

**アップデートと削除。** `line update` で line-cli を更新します。`line uninstall` はプログラム、skill、データを削除します。LINE とトークには影響しません。

## 開発者向け

データを返すコマンドは JSON を出力します。`line help` でコマンドの一覧、`line help --json` でエージェントやスクリプト向けの詳細を確認できます。[CONTRIBUTING.md](CONTRIBUTING.md)、[SECURITY.md](SECURITY.md)、[CHANGELOG.md](CHANGELOG.md) もご覧ください。

## ライセンス

- 公開しているソースコードは [MIT](LICENSE) ライセンスです。
- 公式のビルド済みリリースには非公開のプロトコルコアが含まれます。[NOTICE](NOTICE) をご覧ください。
- 第三者のライセンス：[THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt)。
- LINE は LY Corporation の商標です。line-cli は独立した非公式プロジェクトで、LY Corporation とは関係ありません。
