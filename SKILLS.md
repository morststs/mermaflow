# SKILLS.md — Mermaflow 実装スキル集

このアプリを構成・改修するうえで要となる実装テクニックをまとめる。各項目は独立して
参照できる「How-to」であり、詳細な API は該当ソースを参照すること。

## 1. go-git による SSH / HTTP 認証つきクローン

`git_service.go` の `buildAuth` が肝。URL 形式から SSH / HTTP を判定し、認証方式を切り替える。

- **判定:** `ssh://…` または scp 形式 `user@host:path` を SSH、`http(s)://…` を HTTP とみなす。
- **SSH 鍵:** `gitssh.NewPublicKeys(user, pemBytes, passphrase)`。鍵はファイルパス（`keyPath`）
  かペースト文字列（`keyData`）から読む。パスフレーズ対応。
- **SSH パスワード:** `&gitssh.Password{User: user, Password: pw}`。
- **SSH agent:** `gitssh.NewSSHAgentAuth(user)`。
- **HTTP:** `&githttp.BasicAuth{Username, Password}`（GitHub 等の PAT は Password 欄へ）。
- **ホスト鍵:** 未知ホストで失敗しないよう、`insecure` 時に
  `auth.HostKeyCallback = ssh.InsecureIgnoreHostKey()` を設定（各認証型が `HostKeyCallbackHelper`
  を埋め込んでいる）。本番運用でホスト鍵検証が必要なら `insecure=false` にして known_hosts を使う。

> SSH ユーザー名は URL から抽出（`git@host:` → `git`）。省略時は `git`。

## 2. mirror キャッシュとフェッチ

毎回フルクローンしないよう、`~/.mermaflow/cache/{sha1(URL)}/` に **mirror（bare）** で保持する。

- 初回: `git.PlainClone(dir, true, &git.CloneOptions{URL, Auth, Mirror: true, Tags: git.NoTags})`。
  mirror はリモートの ref をそのまま `refs/heads/*` に写すため、`repo.Branches()` で全ブランチが
  そのまま列挙でき、`repo.Reference(plumbing.NewBranchReferenceName(name))` で tip を解決できる。
- 更新: `repo.Fetch(&git.FetchOptions{RefSpecs: "+refs/heads/*:refs/heads/*", Force: true})`。
  `git.NoErrAlreadyUpToDate` は正常扱い。
- 既定ブランチ: `repo.Reference(plumbing.HEAD, false)` の Symbolic Target から取得。

## 3. コミット履歴 → Mermaid gitGraph 変換（近似アルゴリズム）

純関数 `buildGitGraph`（`gitgraph.go`）に閉じ込め、`gcommit{Hash,Parents,When,Subject}` の
スライスと `branchTip{Name,Hash}` を受け取る。ネットワーク非依存なので単体テスト可能。

手順:

1. **到達可能性:** 各 tip から親方向へ BFS し、コミットごとに「到達可能な tip のビットマスク」を作る。
2. **レーン割り当て:** `lane = マスクの最下位ビット`。tip 配列の先頭が基準ブランチ（最優先）。
   共有コミットは基準へ、固有コミットはそのブランチへ落ちる。
3. **期間フィルタ + 整列:** `[from,to]` で絞り、`When` 昇順（同時刻は Hash）で安定ソート。
4. **発行:**
   - 未生成レーンに初めて来たら、第 1 親のレーンへ `checkout` → `branch <lane>`。
   - レーンが変われば `checkout <lane>`。
   - 親 2 つ以上（マージ）は、生成済みの別レーンを `merge <lane> id:"…"`。
   - それ以外は `commit id:"<sha7>"`。
5. **向き:** 先頭行 `gitGraph LR:`（横長）/ `gitGraph TB:`（縦長）。基準ブランチ名は frontmatter
   `config.gitGraph.mainBranchName` で指定するため、`main` 以外でも先頭レーンにできる。

> 厳密再現は不可能なので**視覚的近似**。分岐点・マージ先が期間外で欠落した場合は基準レーンへ
> フォールバックし、Mermaid 構文が壊れないことを最優先する。

## 4. Monaco Editor（Svelte 5 / Vite）

`monaco.js` でエディタ本体 + Markdown 言語 + Worker のみを取り込みバンドルを絞る
（`?worker` で Worker をバンドルし `self.MonacoEnvironment.getWorker` に渡す）。
`Editor.svelte` は `onMount` で生成、`onDestroy` で dispose。外部からの値更新（向き切替など）は
`editor.getValue()` と比較して差分があるときだけ `setValue` し、変更イベントのループを防ぐ。

## 5. Mermaid 描画とプレビュー書き出し

`Preview.svelte`:

- Mermaid は重いので図があるときだけ動的 import。`mermaid.initialize({startOnLoad:false,
  theme:'dark', securityLevel:'strict'})`、`mermaid.render(id, code)` で SVG を得る。
- `@html` へ差し込む前に `DOMPurify.sanitize(svg)` で XSS 対策。
- **拡大縮小:** ラッパへ `transform: scale(zoom)` を当て、スライダーで 0.3–3.0 倍。
- **SVG 書き出し:** レンダリング済み SVG の `outerHTML` を取得（`mermaidExport.js`）。
- **PNG 書き出し:** SVG を `data:` URL 化 → `Image` へ読み込み → `canvas` へ倍率つきで描画 →
  `canvas.toBlob('image/png')`。
- **クリップボード:**
  - テキスト（マークダウン/SVG）は Go 側 `CopyToClipboard`（Wails runtime）で確実にコピー。
  - 画像は `navigator.clipboard.write([new ClipboardItem({'image/png': blob})])`。WebView が
    セキュアコンテキストでない環境では失敗しうるので、失敗時はファイル保存へフォールバック。
- **ファイル保存:** Go 側 `SaveMarkdown` / `SaveSVG`（テキスト）・`SavePNG`（Base64）が
  ネイティブ保存ダイアログを出して書き出す。

## 6. Wails バインディングとファイル/クリップボード

- Go の bind 対象（`app`, `gitService`）の公開メソッドが `frontend/wailsjs/go/main/*` に生成される。
  API を増減したら `wails generate module`（または `wails build`）で再生成する。
- 保存は `wailsruntime.SaveFileDialog` + `os.WriteFile`。PNG は Base64 を `base64.StdEncoding`
  でデコードしてから書き出す。
- テキストクリップボードは `wailsruntime.ClipboardSetText`。

## 7. UI フロー（App.svelte）

1. 設定ドロワーで リポジトリ URL・認証を入力 → `ListBranches`。
2. ブランチ一覧から最大 3 つ選択（基準ブランチを先頭に）。
3. 期間（全期間 / 開始・終了日）を選択。
4. `GenerateGraph` → 左ペイン Monaco にマークダウン、右ペインに Mermaid プレビュー。
5. ツールバーで 向き（縦長/横長）切替・マークダウンのコピー/保存、プレビューの
   拡大縮小・PNG/SVG コピー/保存。向き切替は生成済みマークダウンの `gitGraph LR:/TB:` 行を
   置換して即再描画する（再クローン不要）。
