<script>
  import { tick } from 'svelte';
  import DOMPurify from 'dompurify';
  import { svgToString, svgToPngBlob, blobToBase64, copyImageToClipboard } from './mermaidExport.js';
  import { CopyToClipboard, SaveSVG, SavePNG } from '../wailsjs/go/main/App.js';

  let { code = '' } = $props();

  let host;                // SVG を差し込むコンテナ
  let zoom = $state(1.4);  // 拡大率（既定を少し大きめに）
  let error = $state('');
  let status = $state('');
  let renderId = 0;

  // Mermaid は重いので初回に一度だけ読み込み・初期化する。
  let mermaidMod = null;
  async function getMermaid() {
    if (!mermaidMod) {
      mermaidMod = (await import('mermaid')).default;
      mermaidMod.initialize({
        startOnLoad: false,
        theme: 'dark',
        securityLevel: 'strict',
      });
    }
    return mermaidMod;
  }

  // code が変わるたびに再描画する。
  $effect(() => {
    const src = code;
    renderPreview(src);
  });

  async function renderPreview(src) {
    error = '';
    if (!src || !src.trim()) {
      if (host) host.innerHTML = '';
      return;
    }
    const myId = ++renderId;
    try {
      const mermaid = await getMermaid();
      const { svg } = await mermaid.render('mermaflow-' + myId, src);
      if (myId !== renderId) return; // 途中で新しい描画が来ていたら破棄
      await tick();
      if (host) host.innerHTML = DOMPurify.sanitize(svg);
    } catch (e) {
      if (myId !== renderId) return;
      if (host) host.innerHTML = '';
      error = String(e?.message || e);
    }
  }

  function currentSvg() {
    const el = host?.querySelector('svg');
    if (!el) throw new Error('プレビューがまだ生成されていません');
    return el;
  }

  function flash(msg) {
    status = msg;
    setTimeout(() => { if (status === msg) status = ''; }, 2000);
  }

  async function copySvg() {
    try {
      await CopyToClipboard(svgToString(currentSvg()));
      flash('SVG をコピーしました');
    } catch (e) { error = String(e?.message || e); }
  }

  async function saveSvg() {
    try {
      const path = await SaveSVG(svgToString(currentSvg()));
      if (path) flash('保存しました: ' + path);
    } catch (e) { error = String(e?.message || e); }
  }

  async function copyPng() {
    try {
      const blob = await svgToPngBlob(currentSvg(), 2);
      await copyImageToClipboard(blob);
      flash('PNG をコピーしました');
    } catch (e) {
      // クリップボード画像に未対応な環境では保存を促す。
      error = String(e?.message || e) + '（「PNG保存」をご利用ください）';
    }
  }

  async function savePng() {
    try {
      const blob = await svgToPngBlob(currentSvg(), 2);
      const b64 = await blobToBase64(blob);
      const path = await SavePNG(b64);
      if (path) flash('保存しました: ' + path);
    } catch (e) { error = String(e?.message || e); }
  }
</script>

<div class="preview-wrap">
  <div class="toolbar">
    <span class="label">プレビュー</span>
    <label class="zoom">
      拡大
      <input type="range" min="0.3" max="3" step="0.1" bind:value={zoom} />
      <span class="zoom-val">{Math.round(zoom * 100)}%</span>
    </label>
    <span class="spacer"></span>
    <button onclick={copySvg}>SVGコピー</button>
    <button onclick={saveSvg}>SVG保存</button>
    <button onclick={copyPng}>PNGコピー</button>
    <button onclick={savePng}>PNG保存</button>
  </div>

  {#if error}
    <div class="error">{error}</div>
  {/if}
  {#if status}
    <div class="status">{status}</div>
  {/if}

  <div class="canvas">
    <div class="scaler" style="transform: scale({zoom});">
      <div bind:this={host} class="diagram"></div>
    </div>
  </div>
</div>

<style>
  .preview-wrap {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: #1e1e1e;
  }
  .toolbar {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 10px;
    border-bottom: 1px solid #333;
    background: #252526;
    flex-wrap: wrap;
  }
  .label { color: #bbb; font-size: 12px; font-weight: 600; }
  .zoom {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: #bbb;
  }
  .zoom-val { width: 40px; text-align: right; }
  .spacer { flex: 1; }
  button {
    background: #333;
    color: #ddd;
    border: 1px solid #444;
    border-radius: 4px;
    padding: 4px 8px;
    font-size: 12px;
    cursor: pointer;
  }
  button:hover { background: #3d3d3d; }
  .error {
    color: #f48771;
    background: #3a1d1d;
    padding: 6px 10px;
    font-size: 12px;
    white-space: pre-wrap;
  }
  .status {
    color: #89d185;
    background: #1d3a24;
    padding: 6px 10px;
    font-size: 12px;
  }
  .canvas {
    flex: 1;
    overflow: auto;
    padding: 16px;
  }
  .scaler {
    transform-origin: top left;
    display: inline-block;
  }
  .diagram :global(svg) {
    max-width: none;
    height: auto;
  }
</style>
