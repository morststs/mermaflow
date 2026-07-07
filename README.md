# Mermaflow

git リポジトリのコミット履歴から **Mermaid の `gitGraph`** を生成するデスクトップアプリ。

指定したリポジトリ（ssh / http）からブランチ一覧を取得し、任意の数のブランチと対象期間を選んで、
条件にマッチした履歴を Mermaid gitGraph として可視化します。左ペインのマークダウン
（Monaco Editor で編集可能）と右ペインのライブプレビューが並び、マークダウンとプレビュー
（PNG / SVG）をクリップボードコピー／ファイル保存できます。

## 主な機能

- リポジトリ指定: **SSH**（鍵 / パスワード / ssh-agent）・**HTTP(S)**（Basic / トークン）
- ブランチ一覧から**任意の数**を選択（先頭が基準ブランチ）
- 期間の絞り込み（**全期間** または 開始日〜終了日）
- Mermaid `gitGraph` マークダウン生成（左）＋ ライブプレビュー（右）
- マークダウンを **Monaco Editor** で編集 → プレビューへ即反映
- **縦長（TB）／横長（LR）** の切り替え
- マークダウンの **クリップボードコピー / ファイル保存**
- プレビューの **拡大縮小**、**PNG / SVG** の **コピー / 保存**

## 技術スタック

- バックエンド: Go 1.23 + Wails v2.12（`go-git` による純 Go の git 実装）
- フロントエンド: Svelte 5（runes）+ Vite 7
- UI: Flowbite Svelte + TailwindCSS 4
- ライセンス: MIT

## ビルド

Podman コンテナ内で完結します（ホストに Go/Node/Wails は不要）。

```bash
# ビルド用イメージ
podman build -t wails-dev .

# 依存解決（初回のみ・go.sum 生成）
podman run --rm -v "$PWD":/app:Z -w /app wails-dev go mod tidy

# テスト
podman run --rm -v "$PWD":/app:Z -w /app wails-dev go test -v ./...

# Linux ビルド
podman run --rm -v "$PWD":/app:Z -w /app wails-dev wails build

# Windows ビルド（build/bin/mermaflow.exe）
podman run --rm -v "$PWD":/app:Z -w /app wails-dev wails build -platform windows/amd64
```

詳細な設計・実装メモは [CLAUDE.md](CLAUDE.md) と [SKILLS.md](SKILLS.md) を参照してください。

## セキュリティ

- 入力した SSH 鍵・パスワード・トークンは**ディスクへ保存しません**（キャッシュは
  コミットオブジェクトのみ）。
- SSH ホスト鍵チェックは既定でスキップ（`insecure`）します。厳密に検証したい場合は
  設定でオフにして `~/.ssh/known_hosts` を利用してください。

## ライセンス

[MIT](LICENSE)。同梱するサードパーティ製ソフトウェアのライセンスは
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md) を参照してください（すべて MIT / BSD / ISC /
Apache-2.0 の寛容ライセンスで、コピーレフトは配布物に含まれません）。
