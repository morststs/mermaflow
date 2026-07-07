# Third-Party Licenses

本プロジェクト（Mermaflow, MIT ライセンス）は以下のサードパーティ製ソフトウェアを利用しています。
配布物（`mermaflow` / `mermaflow.exe`）には、Go 依存（バイナリに静的リンク）とフロントエンド依存
（`frontend/dist` として exe に埋め込み）が含まれます。**すべて寛容（permissive）なライセンス**
（MIT / BSD-2-Clause / BSD-3-Clause / ISC / Apache-2.0）で、GPL / LGPL / AGPL などのコピーレフト
ライセンスは配布物に含まれません。

> 注: 下表は主要な依存を対象としています。推移的依存を含む完全な一覧と正確なバージョンは
> `go.mod` / `go.sum` および `frontend/package.json` / `frontend/package-lock.json` を参照してください。

## ライセンス別サマリ（Go 依存）

`go.mod` に列挙される直接・推移的依存（計 49 モジュール）の内訳:

| ライセンス | モジュール数 |
|---|---|
| MIT | 22 |
| BSD-3-Clause | 13 |
| Apache-2.0 | 7 |
| BSD-2-Clause | 6 |
| ISC | 1 |

### 主要な Go 依存

| パッケージ | バージョン | ライセンス |
|---|---|---|
| github.com/wailsapp/wails/v2 | v2.12.0 | MIT |
| github.com/go-git/go-git/v5 | v5.13.2 | Apache-2.0 |
| github.com/go-git/go-billy/v5 | v5.6.2 | Apache-2.0 |
| github.com/ProtonMail/go-crypto | v1.1.5 | BSD-3-Clause |
| github.com/cloudflare/circl | v1.3.7 | BSD-3-Clause |
| golang.org/x/crypto | v0.33.0 | BSD-3-Clause |
| golang.org/x/net, x/sys, x/text ほか | — | BSD-3-Clause |
| github.com/pjbgf/sha1cd | v0.3.2 | Apache-2.0 |
| github.com/xanzy/ssh-agent | v0.3.3 | Apache-2.0 |
| github.com/skeema/knownhosts | v1.3.0 | Apache-2.0 |
| github.com/kevinburke/ssh_config | v1.2.0 | MIT |
| github.com/emirpasic/gods | v1.18.1 | BSD-2-Clause |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |

## フロントエンド（npm）

配布ビルド（`frontend/dist`）に**実際にバンドルされる**ランタイム依存:

| パッケージ | ライセンス | 用途 |
|---|---|---|
| monaco-editor | MIT | マークダウンエディタ |
| mermaid | MIT | gitGraph 描画 |
| dompurify | Apache-2.0（MPL-2.0 とのデュアル。本プロジェクトは **Apache-2.0** を選択） | SVG サニタイズ |
| svelte（ランタイム） | MIT | UI フレームワーク |

mermaid の推移的依存（d3, cytoscape, katex, dagre-d3-es, khroma など）もバンドルに含まれますが、
いずれも MIT / ISC / BSD / Apache-2.0 の寛容ライセンスです。

### ビルド時のみ利用（配布物には含まれない）

`vite`, `@sveltejs/vite-plugin-svelte`, `tailwindcss`, `@tailwindcss/vite`（および内部の
`lightningcss`：MPL-2.0）は**ビルドツール**であり、生成される配布物には含まれません。MPL-2.0 は
ファイル単位の弱コピーレフトですが、ビルド時利用のみで再配布しないため義務は生じません。

### バンドルされない依存に関する注記（apexcharts）

`apexcharts`（`flowbite` 経由の推移的依存）は収益制限付きの非 OSS ライセンスへ移行しています。
本プロジェクトは **flowbite / flowbite-svelte を一切 import しておらず**、`apexcharts` の
JavaScript は tree-shaking により**配布ビルドに含まれません**（`frontend/dist` に存在しないことを
確認済み）。したがってライセンス上の問題はありません。

## ライセンス全文

各ライセンスの全文は、上記各パッケージのソース（Go: モジュールキャッシュ、npm: `node_modules`）
に同梱される `LICENSE` ファイルを参照してください。MIT / BSD / ISC / Apache-2.0 の各ライセンスは、
著作権表示およびライセンス文の保持を条件に、商用・非商用を問わず利用・再配布・改変を許可しています。
