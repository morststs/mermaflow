<script>
  import { onMount, onDestroy } from 'svelte';
  import monaco from './monaco.js';

  let { value = '', onChange, fontSize = 15 } = $props();

  let container;
  let editor = null;
  // 外部からの value 更新（向き切替など）で change イベントを再発火させないための抑止フラグ。
  let applyingExternal = false;

  onMount(() => {
    editor = monaco.editor.create(container, {
      value,
      language: 'markdown',
      theme: 'vs-dark',
      automaticLayout: true,
      minimap: { enabled: false },
      wordWrap: 'on',
      fontSize,
      scrollBeyondLastLine: false,
      renderWhitespace: 'none',
    });

    editor.onDidChangeModelContent(() => {
      if (applyingExternal) return;
      onChange?.(editor.getValue());
    });
  });

  onDestroy(() => {
    editor?.dispose();
    editor = null;
  });

  // 親の value が外部要因で変わったらエディタへ反映（差分があるときだけ）。
  $effect(() => {
    const v = value;
    if (editor && editor.getValue() !== v) {
      applyingExternal = true;
      editor.setValue(v);
      applyingExternal = false;
    }
  });

  // フォントサイズの変更に追従する。
  $effect(() => {
    editor?.updateOptions({ fontSize });
  });
</script>

<div bind:this={container} class="editor"></div>

<style>
  .editor {
    width: 100%;
    height: 100%;
  }
</style>
