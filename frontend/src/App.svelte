<script>
  import RepoForm from './RepoForm.svelte';
  import BranchSelect from './BranchSelect.svelte';
  import PeriodSelect from './PeriodSelect.svelte';
  import Editor from './Editor.svelte';
  import Preview from './Preview.svelte';
  import { extractMermaid, setOrientation, getOrientation } from './mermaidExport.js';
  import { ListBranches, GenerateGraph } from '../wailsjs/go/main/GitService.js';
  import { CopyToClipboard, SaveMarkdown } from '../wailsjs/go/main/App.js';

  // リポジトリ設定
  let repo = $state({
    url: '',
    authType: 'sshKey',
    username: '',
    password: '',
    keyPath: '',
    keyData: '',
    passphrase: '',
    insecure: true,
  });

  let branches = $state([]);
  let selected = $state([]);
  let listedUrl = $state('');  // 現在の branches / selected を取得したリポジトリ URL
  let allPeriod = $state(true);
  let from = $state('');
  let to = $state('');
  let orientation = $state('LR'); // LR=横長, TB=縦長

  let markdown = $state('');
  let commitCount = $state(0);
  let mermaidCode = $derived(extractMermaid(markdown));

  // URL を変更したのにブランチ一覧を取り直していない状態（＝一覧・選択が古い）。
  let staleList = $state(false);
  $effect(() => {
    staleList = branches.length > 0 && repo.url.trim() !== listedUrl;
  });

  let setupOpen = $state(true);
  let listing = $state(false);
  let generating = $state(false);
  let error = $state('');
  let status = $state('');

  let leftPct = $state(45); // エディタ幅（%）

  function flash(msg) {
    status = msg;
    setTimeout(() => { if (status === msg) status = ''; }, 2000);
  }

  async function onList() {
    error = '';
    listing = true;
    try {
      const list = await ListBranches({ ...repo });
      branches = list;
      listedUrl = repo.url.trim();
      // 前回の選択のうち、今回のリポジトリに実在するものだけを残す（別リポジトリの
      // 選択が残ったまま生成して "reference not found" になるのを防ぐ）。
      const names = new Set(list.map((b) => b.name));
      selected = selected.filter((n) => names.has(n));
      if (selected.length === 0) {
        const def = list.find((b) => b.isDefault) || list[0];
        if (def) selected = [def.name];
      }
    } catch (e) {
      error = String(e?.message || e);
      branches = [];
      selected = [];
      listedUrl = '';
    } finally {
      listing = false;
    }
  }

  async function onGenerate() {
    error = '';
    // URL を変えたのに一覧を取り直していない場合は、古い選択で生成させない。
    if (repo.url.trim() !== listedUrl) {
      error = 'リポジトリが変わりました。先に「ブランチ一覧を取得」し直してください。';
      return;
    }
    if (selected.length === 0) { error = 'ブランチを選択してください。'; return; }
    generating = true;
    try {
      const res = await GenerateGraph({
        repo: { ...repo },
        branches: [...selected],
        allPeriod,
        from,
        to,
        orientation,
        maxCommits: 0,
      });
      markdown = res.markdown;
      commitCount = res.commitCount;
      setupOpen = false;
    } catch (e) {
      error = String(e?.message || e);
    } finally {
      generating = false;
    }
  }

  // 向き切替: 生成済みマークダウンを書き換えて即再描画（再クローン不要）。
  function changeOrientation(dir) {
    orientation = dir;
    if (markdown) markdown = setOrientation(markdown, dir);
  }

  // エディタ編集をマークダウンへ反映。向き状態も追従させる。
  function onEditorChange(v) {
    markdown = v;
    orientation = getOrientation(v);
  }

  async function copyMarkdown() {
    if (!markdown) return;
    try { await CopyToClipboard(markdown); flash('マークダウンをコピーしました'); }
    catch (e) { error = String(e?.message || e); }
  }

  async function saveMarkdownFile() {
    if (!markdown) return;
    try { const p = await SaveMarkdown(markdown); if (p) flash('保存しました: ' + p); }
    catch (e) { error = String(e?.message || e); }
  }

  // スプリッターのドラッグ
  let dragging = false;
  function startDrag(e) {
    dragging = true;
    e.preventDefault();
    window.addEventListener('pointermove', onDrag);
    window.addEventListener('pointerup', endDrag);
  }
  function onDrag(e) {
    if (!dragging) return;
    // .split はサイドバー（設定ドロワー）の右側に位置するため、ウィンドウ左端では
    // なく .split の左端を基準に割合を計算する。これをしないとドラッグ時に
    // ハンドルがサイドバー幅ぶんずれて別の場所へ飛ぶ。
    const el = document.querySelector('.split');
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const pct = ((e.clientX - rect.left) / rect.width) * 100;
    leftPct = Math.min(80, Math.max(20, pct));
  }
  function endDrag() {
    dragging = false;
    window.removeEventListener('pointermove', onDrag);
    window.removeEventListener('pointerup', endDrag);
  }
</script>

<div class="app">
  <header class="topbar">
    <div class="brand">Mermaflow</div>
    <button class="tb" onclick={() => (setupOpen = !setupOpen)}>
      {setupOpen ? '設定を閉じる' : 'リポジトリ設定'}
    </button>

    <span class="sep"></span>

    <div class="orient">
      <span class="lbl">向き</span>
      <button class="tb" class:active={orientation === 'LR'} onclick={() => changeOrientation('LR')}>横長 (LR)</button>
      <button class="tb" class:active={orientation === 'TB'} onclick={() => changeOrientation('TB')}>縦長 (TB)</button>
    </div>

    <span class="sep"></span>

    <button class="tb" onclick={copyMarkdown} disabled={!markdown}>MDコピー</button>
    <button class="tb" onclick={saveMarkdownFile} disabled={!markdown}>MD保存</button>

    <span class="spacer"></span>
    {#if commitCount > 0}<span class="count">{commitCount} commits</span>{/if}
  </header>

  {#if status}<div class="toast ok">{status}</div>{/if}
  {#if error}<div class="toast err">{error}</div>{/if}

  <div class="body">
    {#if setupOpen}
      <aside class="setup">
        <h2>リポジトリ</h2>
        <RepoForm bind:repo loading={listing} onList={onList} />
        <hr />
        {#if staleList}
          <div class="warn">URL が変わりました。「ブランチ一覧を取得」で更新してください。</div>
        {/if}
        <BranchSelect {branches} bind:selected />
        <hr />
        <PeriodSelect bind:allPeriod bind:from bind:to />
        <button class="generate" onclick={onGenerate} disabled={generating || staleList || selected.length === 0}>
          {generating ? '生成中…' : 'gitGraph を生成'}
        </button>
      </aside>
    {/if}

    <div class="split">
      <div class="pane" style="width: {leftPct}%;">
        {#if markdown}
          <Editor value={markdown} onChange={onEditorChange} />
        {:else}
          <div class="placeholder">
            リポジトリ設定からブランチと期間を選び、<br />「gitGraph を生成」してください。
          </div>
        {/if}
      </div>
      <div
        class="divider"
        role="separator"
        aria-orientation="vertical"
        aria-label="ペインの境界"
        onpointerdown={startDrag}
      ></div>
      <div class="pane" style="width: {100 - leftPct}%;">
        <Preview code={mermaidCode} />
      </div>
    </div>
  </div>
</div>

<style>
  .app { display: flex; flex-direction: column; height: 100vh; }
  .topbar {
    display: flex; align-items: center; gap: 8px;
    padding: 6px 12px; background: #252526; border-bottom: 1px solid #333;
  }
  .brand { font-weight: 700; color: #4dd0e1; font-size: 15px; margin-right: 6px; }
  .sep { width: 1px; height: 20px; background: #3c3c3c; margin: 0 2px; }
  .spacer { flex: 1; }
  .count { color: #888; font-size: 12px; }
  .orient { display: flex; align-items: center; gap: 4px; }
  .orient .lbl { color: #999; font-size: 12px; }
  .tb {
    background: #333; color: #ddd; border: 1px solid #444;
    border-radius: 4px; padding: 4px 9px; font-size: 12px; cursor: pointer;
  }
  .tb:hover:not(:disabled) { background: #3d3d3d; }
  .tb.active { background: #0e639c; border-color: #0e639c; color: #fff; }
  .tb:disabled { opacity: 0.45; cursor: not-allowed; }

  .toast { padding: 6px 12px; font-size: 12px; }
  .toast.ok { background: #1d3a24; color: #89d185; }
  .toast.err { background: #3a1d1d; color: #f48771; white-space: pre-wrap; }

  .body { flex: 1; display: flex; min-height: 0; }
  .setup {
    width: 340px; flex-shrink: 0; overflow-y: auto;
    background: #252526; border-right: 1px solid #333;
    padding: 14px; display: flex; flex-direction: column; gap: 12px;
  }
  .setup h2 { font-size: 14px; color: #ccc; margin: 0; }
  .warn {
    background: #3a2f14; color: #e6c07b; border: 1px solid #6b5a2a;
    border-radius: 5px; padding: 7px 9px; font-size: 12px;
  }
  .setup hr { border: none; border-top: 1px solid #333; margin: 2px 0; }
  .generate {
    margin-top: 4px; background: #16825d; color: #fff; border: none;
    border-radius: 5px; padding: 10px; font-size: 13px; font-weight: 700; cursor: pointer;
  }
  .generate:hover:not(:disabled) { background: #1a9e70; }
  .generate:disabled { opacity: 0.5; cursor: not-allowed; }

  .split { flex: 1; display: flex; min-width: 0; }
  .pane { height: 100%; min-width: 0; overflow: hidden; }
  .divider {
    width: 6px; cursor: col-resize; background: #333; flex-shrink: 0;
  }
  .divider:hover { background: #0e639c; }
  .placeholder {
    display: flex; align-items: center; justify-content: center;
    height: 100%; color: #777; font-size: 13px; text-align: center; line-height: 1.8;
  }
</style>
