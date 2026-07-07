<script>
  let { branches = [], selected = $bindable([]), max = 3 } = $props();

  function toggle(name) {
    if (selected.includes(name)) {
      selected = selected.filter((n) => n !== name);
    } else if (selected.length < max) {
      selected = [...selected, name];
    }
  }

  // 選択順のインデックス（1 = 基準ブランチ）を返す。
  function orderOf(name) {
    const i = selected.indexOf(name);
    return i < 0 ? 0 : i + 1;
  }

  function fmtDate(s) {
    if (!s) return '';
    const d = new Date(s);
    return isNaN(d) ? '' : d.toLocaleString();
  }
</script>

<div class="branches">
  <div class="head">
    <span>ブランチを選択（最大 {max}・先頭が基準）</span>
    <span class="count">{selected.length}/{max}</span>
  </div>

  {#if branches.length === 0}
    <div class="empty">先に「ブランチ一覧を取得」してください。</div>
  {:else}
    <ul>
      {#each branches as b (b.name)}
        {@const on = selected.includes(b.name)}
        {@const disabled = !on && selected.length >= max}
        <li class:on class:disabled>
          <label>
            <input type="checkbox" checked={on} {disabled} onchange={() => toggle(b.name)} />
            {#if orderOf(b.name)}
              <span class="order">{orderOf(b.name)}</span>
            {/if}
            <span class="name">
              {b.name}
              {#if b.isDefault}<span class="badge">default</span>{/if}
            </span>
          </label>
          <div class="meta">
            <span class="subject">{b.subject}</span>
            <span class="date">{fmtDate(b.lastCommit)}</span>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .branches { display: flex; flex-direction: column; gap: 6px; }
  .head { display: flex; justify-content: space-between; font-size: 13px; font-weight: 600; color: #ccc; }
  .count { color: #888; font-weight: 400; }
  .empty { color: #888; font-size: 12px; padding: 8px 0; }
  ul { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 4px; max-height: 260px; overflow-y: auto; }
  li {
    border: 1px solid #333;
    border-radius: 5px;
    padding: 6px 8px;
    background: #1e1e1e;
  }
  li.on { border-color: #0e639c; background: #16303f; }
  li.disabled { opacity: 0.5; }
  label { display: flex; align-items: center; gap: 8px; font-size: 13px; color: #e0e0e0; cursor: pointer; }
  .order {
    display: inline-flex; align-items: center; justify-content: center;
    width: 18px; height: 18px; border-radius: 50%;
    background: #0e639c; color: #fff; font-size: 11px; font-weight: 700;
  }
  .name { display: flex; align-items: center; gap: 6px; }
  .badge { font-size: 10px; background: #444; color: #ddd; border-radius: 3px; padding: 1px 5px; }
  .meta { display: flex; justify-content: space-between; gap: 8px; margin-top: 2px; padding-left: 24px; font-size: 11px; color: #888; }
  .subject { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .date { flex-shrink: 0; }
</style>
