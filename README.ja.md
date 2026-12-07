<h1 align="center">fuck_baidunetdisk</h1>

<p align="center">
  <strong>百度網盤クライアント高速ダウンロードツール</strong><br>
  <sub>加速チケット無制限 · 加速時間無制限</sub>
</p>

<p align="center">
  <a href="https://github.com/Futureppo/fuck_baidunetdisk">プロジェクト</a> ·
  <a href="https://github.com/Futureppo/fuck_baidunetdisk/releases">Releases</a> ·
  <a href="LICENSE">ライセンス</a>
</p>

<p align="center">
  <a href="https://github.com/Futureppo/fuck_baidunetdisk/releases"><img alt="Release" src="https://img.shields.io/github/v/release/Futureppo/fuck_baidunetdisk?display_name=tag&sort=semver"></a>
  <img alt="License" src="https://img.shields.io/badge/license-PolyForm%20Noncommercial%201.0.0-blue">
  <img alt="Platform" src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white">
</p>

<p align="center">
  <a href="https://trendshift.io/repositories/392561?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-392561" target="_blank" rel="noopener noreferrer"><img src="assets/trendshift-go-daily-3.svg" alt="Futureppo%2Ffuck_baidunetdisk | Trendshift" width="250" height="55"/></a>
</p>

<p align="center">
  <a href="README.zh-CN.md">简体中文</a> | <a href="README.md">English</a> | <a href="README.ja.md">日本語</a>
</p>

---

> [!WARNING]
> **使用前に必ずお読みください：** 本ツールはローカル CA 証明書をインストールし、クライアントのプロキシまたはシステムの hosts を変更し、ローカルポートを待ち受け、百度網盤クライアントのプロセスを終了・再起動します。高権限かつ高リスクな操作です。必ず以下の完全な「免責事項」をお読みください。使用を続けることは、同意したものとみなされます。

## 免責事項

> 使用前に本免責事項をすべてお読みください。本ツールをダウンロード、実行、または使用を継続することにより、以下のすべての内容を理解し、自発的に受け入れたものとみなされます。同意しない場合は、直ちに使用を中止し、本ツールおよび関連ファイルを削除してください。

1. **非公式性**：本プロジェクトは個人によるオープンソースプロジェクトであり、Baidu 社および百度網盤公式とは一切関係ありません。同社による承認、推奨、サポートを受けたものではありません。文中の名称および商標は、それぞれの権利者に帰属します。
2. **利用目的**：本ツールは個人の学習、研究、技術交流のみを目的としています。商業利用、転売、代行ダウンロード、違法な利益獲得、その他法令や公序良俗に反する用途には使用できません。
3. **利用規約上のリスク**：本ツールの使用は百度網盤のユーザー契約、利用規約、運営ルールに違反する可能性があり、速度制限、機能制限、会員特典の異常、警告、アカウント停止などの結果を招く可能性があります。
4. **データとアカウントのリスク**：本ツールはローカルプロキシと HTTPS 中間者証明書を使用し、特定のリクエストを書き換えます。この仕組みは悪用、設定ミス、証明書秘密鍵の漏洩などのリスクがあり、ダウンロード中断、ファイル破損、データ損失、プライバシー漏洩、アカウント情報の露出を招く可能性があります。信頼できないネットワークやデバイスでは使用せず、データをバックアップしてください。
5. **システムとデバイスのリスク**：本プログラムはローカル CA 証明書のインストール、クライアントのプロキシ設定または `/etc/hosts` の変更、ローカルポートの待ち受け、百度網盤プロセスの終了・再起動を行います。セキュリティソフト、ファイアウォール、他のプロキシ、既存の証明書環境と競合し、ネットワーク異常やシステムの不安定化を招く可能性があります。
6. **法的責任**：お住まいの国または地域の法律で認められる範囲内でのみ使用してください。本ツールの使用または使用不能によって生じる直接的・間接的な結果、紛争、法的責任はすべて利用者が負い、作者および貢献者は一切責任を負いません。
7. **無保証**：本ツールは「現状のまま」提供され、可用性、安定性、安全性、特定目的への適合性について、明示・黙示を問わずいかなる保証も行いません。問題の修正や継続的な更新も約束しません。
8. **責任の制限**：適用法が許す最大限の範囲で、作者および貢献者は、本ツールの使用によるアカウントの損失、データ損失、デバイスの損傷、利益の損失、その他あらゆる直接的・間接的損失について責任を負いません。
9. **同意の確認**：本プログラムは起動時に本免責事項を表示し、`同意` または `y` の入力を求めます。確認しない場合は終了します。使用を継続することは、本免責事項を読み、理解し、同意したものとみなされます。
10. **クリーンアップの義務**：使用を停止した後は、「設定とクリーンアップ」の章に従って `-uninstall` を実行し、実行時設定の復元、証明書信頼の削除、状態の削除を行い、残留設定が今後の利用に影響しないようにしてください。

---

実測では、1 枚の加速チケットは約 5 分を超えると速度が低下します。新しいチケットを開いて続行してください。1 回の利用時間は 300 秒未満にすることを推奨します。

## 対応プラットフォーム

| プラットフォーム | 介入方法 | 権限 | クライアントプロキシ |
| --- | --- | --- | --- |
| Windows | クライアントプロキシをローカルのランダムポートへ | 現在のユーザー | 自動設定 |
| macOS | `/etc/hosts` + ローカル 80/443 | `sudo` | 「プロキシ不使用」に設定 |
| Linux | `/etc/hosts` + ローカル 80/443 | `sudo` | 「プロキシ不使用」に設定 |

> **注意**：Windows 版は実機でテスト済みです。macOS/Linux 版は現在クロスコンパイルと静的チェックのみ完了しており、実機検証は行っていません。問題が発生した場合は、OS のバージョン、アーキテクチャ、百度網盤のバージョン、完全なログを添えて Issue を投稿してください。

## 動作環境

- Windows 10 / Windows 11、x64、x86、ARM64。
- macOS（Intel または Apple Silicon）。百度網盤アプリが `/Applications` または `~/Applications` にあること。
- Linux x64 または ARM64。百度網盤クライアントが `/opt/baidunetdisk/baidunetdisk` にあること。
- macOS/Linux では `sudo` が必要で、80 番と 443 番ポートが未使用であること。
- ソースからビルドするには Go 1.26 以上が必要です。

## 使用方法

`-restore` で設定を復元できます。`-uninstall` は既定で対話確認を求め、`-yes` で省略できます。

> [!NOTE]
> 診断のため、完全なリクエスト URI とエラーレスポンス本文をログに記録します。ログにはアカウント識別子、署名パラメータ、ファイル情報が含まれる場合があります。Issue を投稿する前に機密情報を削除してください。

### Windows

1. **Releases** から `fuck_baidunetdisk-windows-*.exe` をダウンロードします。
2. 百度網盤クライアントがインストール済みで、ログイン済みであることを確認します。
3. プログラムを実行し、加速時間を入力します。既定値は 600 秒で、300 秒を推奨します。
4. 初回実行時に証明書のインストール確認が表示されるので、「はい」を選択してローカル CA を信頼します。
5. プログラムはクライアントを自動検索して再起動します。見つからない場合は、インストールディレクトリまたは `BaiduNetdisk.exe` のパスを入力するか、自分でクライアントを起動することを選択できます。
6. クライアントで加速入口を開き、加速チケットを使用します。コンソールで次のチケットの秒数を入力し、Enter を押すとすぐに反映されます。ダウンロード終了後、コンソールで Enter を押すとプロキシ設定が復元されます。

### macOS

```bash
chmod +x fuck_baidunetdisk-darwin-arm64
sudo ./fuck_baidunetdisk-darwin-arm64
```

Apple Silicon では `darwin-arm64`、Intel Mac では `darwin-x64` を使用します。Gatekeeper にブロックされた場合は、「システム設定 → プライバシーとセキュリティ」で実行を許可してください。

起動後、百度網盤のプロキシを「プロキシ不使用」に設定してください。終了後、Enter または `Ctrl+C` を押すと、`/etc/hosts` が復元され、クライアントが再起動されます。

### Linux

```bash
chmod +x fuck_baidunetdisk-linux-x64
sudo ./fuck_baidunetdisk-linux-x64
```

ARM64 デバイスでは `fuck_baidunetdisk-linux-arm64` を使用します。起動後も同様に、クライアントのプロキシを「プロキシ不使用」に設定してください。終了後、Enter または `Ctrl+C` を押すと、`/etc/hosts` が復元され、クライアントが再起動されます。

### Docker（隔離された Linux デスクトップ）

ホストの CA や hosts を変更せず、クライアントと本ツールをコンテナで利用するには [Docker セットアップ](docker/README.md) を参照してください。高速化は明示的なオプトインが必要です。


## コマンドラインオプション

```text
fuck_baidunetdisk[.exe] [-seconds N] [-restore] [-uninstall [-yes]] [-force-hosts-backup]
```

| オプション | 説明 |
| --- | --- |
| `-seconds N` | 加速時間（秒）。省略した場合、または 0 以下の場合は実行時に入力を求められます。 |
| `-restore` | この実行で記録したプロキシ設定または `/etc/hosts` を復元します。クライアントは、元々実行中で自動起動が有効な場合にのみ再起動します。 |
| `-uninstall` | 完全アンインストール：実行時設定を復元し、本ツールが追加したシステム/クライアント証明書の信頼と追記ブロックを削除し、CA、操作ジャーナル、バックアップを削除します。 |
| `-yes` | `-uninstall` の対話確認を省略します（スクリプト用）。 |
| `-force-hosts-backup` | Unix 専用：`/etc/hosts.fuck_baidunetdisk.bak` で現在の hosts を明示的に上書きします。以降の変更は失われます。既定では決して使用しません。 |

macOS/Linux で `-restore` または `-uninstall` を使用する場合も `sudo` が必要です：

```bash
sudo ./fuck_baidunetdisk-linux-x64 -restore
sudo ./fuck_baidunetdisk-linux-x64 -uninstall
```

同時に実行できるインスタンスは 1 つだけです。`-restore` と `-uninstall` も同じロックを使用し、他のインスタンスが保持している場合は実行を拒否します。

終了コード：`0` 成功、`1` 初期化/実行失敗（ロールバック済みまたは外部変更なし）、`2` 復元/アンインストール不完全（設定または信頼が変更されたまま）、`3` 設定は復元されたがクライアントの再起動に失敗。

## クライアントのパス

- Windows：`%APPDATA%\baidu\BaiduNetdisk`、`%LOCALAPPDATA%`、`%ProgramFiles%` 配下の一般的なインストール先を自動検索します。見つからない場合は手動でパスを入力できます。
- macOS：`/Applications/*.app` と `~/Applications/*.app` を検索し、名前に `BaiduNetdisk` または `百度网盘` を含むアプリを対象にします。
- Linux：`/opt/baidunetdisk/baidunetdisk` のみを検索します。

## 設定とクリーンアップ

### Windows

以下の場所が関係します：

- `%LOCALAPPDATA%\fuck_baidunetdisk\`：ローカル CA とクライアント状態。
- `%APPDATA%\baidu\BaiduNetdisk\users\ProxySetting.ini`：クライアントのプロキシ設定。`.speedup-backup` バックアップを保持します。
- クライアントディレクトリの `cacert.pem`：ローカル CA を追記。`.speedup-backup` バックアップを保持します。
- 現在のユーザーの `Root` 証明書ストア：`fuck_baidunetdisk Local CA` をインストールします。

クリーンアップ（推奨）：

1. `fuck_baidunetdisk.exe -uninstall` を実行して確認します。スクリプトでは `-uninstall -yes` を使用できます。
2. プロキシ設定を復元し、クライアント `cacert.pem` に追記した CA ブロックを削除し、現在のユーザーの `Root` ストアから `fuck_baidunetdisk Local CA` を削除し、`%LOCALAPPDATA%\fuck_baidunetdisk` を削除します。
3. 本ツールが追加した内容のみを削除し、後から追加した設定は保持します。

プログラムを実行できない場合は、`ProxySetting.ini` を手動で復元し、「ユーザー証明書の管理」から `fuck_baidunetdisk Local CA` を削除し、`%LOCALAPPDATA%\fuck_baidunetdisk` を削除してください。

### macOS / Linux

以下の場所が関係します：

- `/etc/hosts`：`# fuck_baidunetdisk begin/end` マーカーを書き込みます。
- `/etc/hosts.fuck_baidunetdisk.bak`：hosts の元のバックアップ。
- `~/.fuck_baidunetdisk/`：ローカル CA と証明書ファイル。`sudo` で実行した場合は root ユーザーのホームディレクトリ配下にあり、macOS では通常 `/var/root/.fuck_baidunetdisk`、Linux では通常 `/root/.fuck_baidunetdisk` です。
- macOS のシステムキーチェーンまたは Linux のシステム CA ディレクトリ：`fuck_baidunetdisk Local CA` をインストールします。

クリーンアップ（完全アンインストールを推奨）：

```bash
# macOS
sudo ./fuck_baidunetdisk-darwin-arm64 -uninstall

# Linux
sudo ./fuck_baidunetdisk-linux-x64 -uninstall
```

`-uninstall` は hosts を復元し、クライアント `cacert.pem` に追記した CA ブロックを削除し、macOS のシステムキーチェーンまたは Linux のシステム CA/NSS から本ツールの証明書を削除し、CA、ジャーナル、バックアップを削除します。失敗時はジャーナルと秘密鍵を保持して再試行できるようにし、非ゼロで終了します。

プログラムを実行できない場合は、`/etc/hosts` のマーカーブロックを復元し、以下を実行してください：

```bash
# macOS
sudo security delete-certificate -c "fuck_baidunetdisk Local CA" /Library/Keychains/System.keychain
sudo rm -rf /var/root/.fuck_baidunetdisk

# Linux
sudo rm -f /usr/local/share/ca-certificates/fuck_baidunetdisk.crt
sudo update-ca-certificates
sudo rm -rf /root/.fuck_baidunetdisk
```

## よくある質問

**macOS/Linux で `sudo` を求められる**

macOS/Linux の 2 つの実装では `/etc/hosts` の変更、80/443 番ポートの待ち受け、システム CA のインストールが必要なため、root で実行する必要があります。

**80 番または 443 番ポートが使用中と表示される**

先にポートを使用しているサービスを停止してください。例：ローカル Web サーバー、リバースプロキシ、Docker のポートマッピングなど。

**クライアントがネットワークに接続できない、または高速化に失敗する**

クライアントのプロキシが「プロキシ不使用」に設定されていることを確認してください。それでも失敗する場合は、クライアントのリソースディレクトリにある `cacert.pem` にローカル CA が含まれているか、システム CA がインストールされているかを確認してください。

**百度網盤クライアントが見つからないと表示される**

Windows ではパス選択の流れになります。macOS ではアプリが `/Applications` または `~/Applications` にあることを、Linux ではクライアントが `/opt/baidunetdisk` にあることを確認してください。

**終了後に設定が復元されていない**

`-restore` を実行してください。操作ジャーナルを読み、プロキシ設定または `/etc/hosts` を復元します。失敗時は成功を表示せず、ジャーナルを保持して非ゼロで終了するため、再試行できます。設定は復元されたがクライアントの再起動に失敗した場合、終了コードは `3` です。手動でクライアントを起動するか、再度 `-restore` を実行してください。

**hosts のマーカーが破損している**

`begin`/`end` マーカーが不一致、重複、または順序が誤っている場合、プログラムは中止し `/etc/hosts` を変更しません。以降の変更を破棄してよいと確認した場合にのみ `-force-hosts-backup` を使用してください。

**セキュリティソフトの警告**

本プログラムは証明書の信頼ストア、システム hosts、またはクライアントのプロキシ設定を変更し、クライアントプロセスを終了・再起動するため、ヒューリスティック警告が発生する場合があります。提供元とコードを確認した上で許可してください。

## フィードバック

Issue を投稿する前に、最新の Release を使用していることを確認し、OS、アーキテクチャ、百度網盤のバージョン、プログラムのバージョン、再現手順を記載してください。アカウント名、Cookie、Token などの機密情報は貼り付けないでください。macOS/Linux の問題については、ディストリビューション名と完全なターミナル出力を記載してください。

## ライセンス

本プロジェクトは [PolyForm Noncommercial License 1.0.0](LICENSE) の下で提供されます。個人の学習、研究、実験、趣味のプロジェクト、非営利組織による利用などの非商業利用は許可されます。**商業利用は固く禁止します。** 変更または配布する場合は、本ライセンスと `Required Notice` を保持する必要があります。

コミュニティリンク：[LINUX DO](https://linux.do/)。

## Star ヒストリー

<a href="https://star-history.com/#Futureppo/fuck_baidunetdisk&Date">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=Futureppo/fuck_baidunetdisk&type=Date&theme=dark" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=Futureppo/fuck_baidunetdisk&type=Date" />
    <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=Futureppo/fuck_baidunetdisk&type=Date" />
  </picture>
</a>
