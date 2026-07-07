# CLAUDE.md — Mermaflow

## プロジェクト概要

Wails v2 + Svelte 5 で構築された、**git リポジトリから Mermaid の gitGraph マークダウンを
生成する**デスクトップアプリ（アプリ名: Mermaflow）。

指定した git リポジトリ（ssh / http）からブランチ一覧を取得し、最大 3 ブランチと対象期間を
選んで、条件にマッチしたコミット履歴を Mermaid `gitGraph` として可視化する。左ペインに
マークダウン（Monaco Editor で編集可能）、右ペインにライブプレビューを表示し、
マークダウン／プレビュー（PNG・SVG）をクリップボードコピー／ファイル保存できる。

クローンした履歴は `~/.mermaflow/cache/{URLハッシュ}/`（bare / mirror）にキャッシュする。

## 技術スタック

- **バックエンド:** Go 1.23 + Wails v2.12
- **フロントエンド:** Svelte 5（runes）+ Vite 7
- **UIフレームワーク:** Flowbite Svelte 1.x + TailwindCSS 4（`@tailwindcss/vite`）
- **Go依存:** `github.com/go-git/go-git/v5`（純 Go git 実装・クローン/フェッチ/履歴走査）、
  `golang.org/x/crypto/ssh`（SSH ホスト鍵コールバック）
- **JS依存:** `monaco-editor`（マークダウン編集）, `mermaid`（gitGraph 描画）,
  `dompurify`（SVG サニタイズ）, `flowbite-svelte`, `flowbite-svelte-icons`

## 開発環境

### Podman 必須（コンテナ内で完結）

ホストに Go/Node/Wails はインストールしない。全てのビルド・テストは Podman コンテナ内で実行する。
Windows 用 exe のクロスビルドまでコンテナ内で完結する。

```bash
# Podman イメージのビルド（初回 or Dockerfile 変更時）
podman build -t wails-dev .

# 依存解決（go.sum 生成。go.mod のみコミットしているため初回に必須）
podman run --rm -v "$PWD":/app:Z -w /app wails-dev go mod tidy

# Go テスト
podman run --rm -v "$PWD":/app:Z -w /app wails-dev go test -v ./...

# Wails ビルド（Linux）
podman run --rm -v "$PWD":/app:Z -w /app wails-dev wails build

# Wails ビルド（Windows）
podman run --rm -v "$PWD":/app:Z -w /app wails-dev wails build -platform windows/amd64

# フロントエンド npm コマンド
podman run --rm -v "$PWD":/app:Z -w /app/frontend wails-dev npm install <package>
```

> `:Z` は SELinux 環境でのマウントラベル付け。不要な環境では外してよい。

### イメージ内容 (wails-dev)

- Go 1.23, Node.js 22 LTS（NodeSource）, Wails CLI v2.12.0
- libgtk-3-dev, libwebkit2gtk-4.0/4.1-dev（Linux ビルド用）
- gcc-mingw-w64-x86-64, nsis（Windows クロスコンパイル用）

> 注意: Svelte 5 / Vite 7 系は Node 20.19+ / 22.12+ を要求するため、イメージは Node 22 を使用。

## プロジェクト構成

```
mermaflow/
├── main.go                  # Wails エントリポイント、GitService 初期化
├── app.go                   # App 構造体（ライフサイクル + クリップボード/ファイル保存/OpenURL）
├── git_service.go           # GitService（クローン/フェッチ・ブランチ一覧・gitGraph 生成・SSH/HTTP 認証）
├── gitgraph.go              # コミット列 → Mermaid gitGraph 変換（純関数・ネットワーク非依存）
├── gitgraph_test.go         # gitGraph 生成ロジックの単体テスト（合成コミットグラフ）
├── Dockerfile               # ビルド用イメージ（Podman でビルド）
├── wails.json               # Wails 設定（outputfilename: mermaflow）
├── .github/workflows/
│   └── release.yml          # v* タグ push で Windows exe をビルドし Release へ添付
├── frontend/
│   ├── svelte.config.js     # vitePreprocess({ script: true })（後述の「ビルド注意点」参照）
│   ├── vite.config.js       # Vite + svelte + @tailwindcss/vite
│   ├── src/
│   │   ├── main.js          # Svelte マウント
│   │   ├── style.css        # グローバルスタイル（Tailwind + ダークテーマ）
│   │   ├── monaco.js        # Monaco Editor のスリム構成（エディタ + Markdown + Worker）
│   │   ├── mermaidExport.js # Mermaid SVG → PNG/SVG 書き出し・クリップボードコピー ユーティリティ
│   │   ├── App.svelte       # ルート（状態管理 + 設定ドロワー + 左右スプリッター + ツールバー）
│   │   ├── RepoForm.svelte  # リポジトリ URL・認証（SSH 鍵/パスワード, HTTP）入力
│   │   ├── BranchSelect.svelte # ブランチ一覧チェックボックス（最大 3 選択・基準ブランチ指定）
│   │   ├── PeriodSelect.svelte # 期間（全期間 or 開始/終了日）選択
│   │   ├── Editor.svelte    # Monaco Editor によるマークダウン編集
│   │   └── Preview.svelte   # Mermaid プレビュー（拡大縮小・PNG/SVG コピー/保存）
│   └── wailsjs/             # Wails 自動生成バインディング（wails build/generate で再生成）
├── build/bin/               # ビルド出力先（mermaflow / mermaflow.exe）
├── LICENSE                  # MIT
└── README.md
```

## Go Backend API

### App（app.go）

| メソッド | 説明 |
|---------|------|
| `CopyToClipboard(text)` | テキストを OS クリップボードへコピー（Wails runtime） |
| `SaveMarkdown(content)` | マークダウンを保存（保存ダイアログ・既定 `gitgraph.md`）。戻り値は保存先パス |
| `SaveSVG(content)` | SVG を保存（既定 `gitgraph.svg`） |
| `SavePNG(base64Data)` | Base64 の PNG を保存（既定 `gitgraph.png`） |
| `OpenURL(url)` | OS 既定のブラウザで URL を開く |

### GitService（git_service.go）

| メソッド | 説明 |
|---------|------|
| `ListBranches(RepoRequest)` | リポジトリをクローン/フェッチしてブランチ一覧（既定ブランチ先頭・最終コミット日時付き）を返す |
| `GenerateGraph(GraphRequest)` | 選択ブランチ + 期間の履歴から Mermaid gitGraph マークダウンを生成 |

`RepoRequest` は URL と認証情報を持つ。認証は URL 形式（`ssh://` / `git@host:` を SSH、
`http(s)://` を HTTP と判定）と `authType` で切り替える:

- `sshKey` … 秘密鍵（`keyPath` またはペースト `keyData` + 任意 `passphrase`）
- `sshPassword` … SSH パスワード認証
- `sshAgent` … ssh-agent
- `http` … HTTP Basic 認証（`username` / `password`。トークンは password 欄へ）

`insecure: true` で SSH ホスト鍵チェックをスキップする（未知ホストのクローンを許可。既定 true）。

## Mermaid gitGraph 生成ロジック（gitgraph.go）

1. 選択ブランチの tip から親をたどり到達可能なコミットを収集（最大走査数で上限）。
2. 各コミットに「どの選択ブランチから到達可能か」をビットマスクで記録。
3. コミットの**レーン**＝到達可能な最優先ブランチ（先頭 = 基準ブランチ）。共有コミットは
   基準レーンへ、ブランチ固有のコミットはそのレーンへ割り当てる。
4. 期間フィルタを適用し、コミット時刻の昇順に並べる（同時刻はハッシュで安定ソート）。
5. Mermaid の `branch` / `checkout` / `commit` / `merge` を発行。マージコミットは第 2 親の
   レーンを `merge` する。基準ブランチ名は frontmatter `config.gitGraph.mainBranchName` で指定。
6. 向き（縦長 = `gitGraph TB:` / 横長 = `gitGraph LR:`）を先頭行に埋め込む。

> 任意履歴を厳密に再現するのは Mermaid の表現力の都合で不可能なため、**視覚的近似**を優先する
> 実装。分岐点は「そのレーンで最初に現れたコミットの第 1 親のレーン」から張る。

## メモリ / キャッシュ

- クローンは `~/.mermaflow/cache/{sha1(URL)}/` に **mirror（bare）** で保持し、再アクセス時は
  `fetch` で更新する。壊れたキャッシュは削除して再クローンする。

## ビルド注意点（svelte.config.js）

`frontend/svelte.config.js` は **必須**。`vitePreprocess({ script: true })` を有効化している。
flowbite-svelte は TypeScript 入りの `.svelte` を配布しており、Svelte 5 の組み込み TS 除去では
一部の型注釈が残って Rollup ビルドが失敗する。esbuild による script トランスパイルを明示する
ことで取り込めるようにしている。この設定を削除するとビルドが壊れる。

## リリース

- `.github/workflows/release.yml` が `v*` タグ（例: `v1.0.0`）の push で起動。
- `windows-latest` 上で `wails build -platform windows/amd64` を実行し、exe を
  `mermaflow-windows-amd64.zip`（LICENSE / README.md 同梱）に圧縮して Release に添付する
  （`workflow_dispatch` でも手動実行可）。

## コーディング規約

- Go: 標準フォーマット（`gofmt`）。純ロジックは `gitgraph.go` に分離し `_test.go` で検証。
- Svelte 5（runes）: props は `$props()`、状態は `$state`/`$derived`/`$effect`、親への通知は
  コールバック props（`onXxx`）、イベントは `onclick` 等のネイティブ属性。
- コミットメッセージ: `feat:` / `fix:` / `chore:` プレフィックス。
- 言語: コード内コメントは日本語 OK、識別子は英語。

## 公開・ライセンス

- ライセンス: **MIT**（`LICENSE`）。
- **秘密鍵・認証情報はコミットしない。** アプリはユーザー入力の鍵/パスワードをディスクへ
  保存しない（キャッシュはコミットオブジェクトのみ）。
