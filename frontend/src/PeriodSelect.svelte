<script>
  let { allPeriod = $bindable(true), from = $bindable(''), to = $bindable('') } = $props();
</script>

<div class="period">
  <div class="head">対象期間</div>
  <label class="radio">
    <input type="radio" value={true} bind:group={allPeriod} />
    <span>全期間</span>
  </label>
  <label class="radio">
    <input type="radio" value={false} bind:group={allPeriod} />
    <span>期間を絞る</span>
  </label>

  {#if !allPeriod}
    <div class="range">
      <label class="field">
        <span>開始日</span>
        <input type="date" bind:value={from} />
      </label>
      <label class="field">
        <span>終了日</span>
        <input type="date" bind:value={to} />
      </label>
    </div>
    <small class="hint">どちらか一方だけの指定も可能です。</small>
  {/if}
</div>

<style>
  .period { display: flex; flex-direction: column; gap: 6px; }
  .head { font-size: 13px; font-weight: 600; color: #ccc; }
  .radio { display: flex; align-items: center; gap: 8px; font-size: 13px; color: #ddd; cursor: pointer; }
  .range { display: flex; gap: 10px; margin-top: 4px; }
  .field { display: flex; flex-direction: column; gap: 3px; font-size: 12px; color: #bbb; }
  input[type="date"] {
    background: #1e1e1e; color: #e0e0e0; border: 1px solid #3c3c3c;
    border-radius: 5px; padding: 6px 8px; font-size: 13px; font-family: inherit;
  }
  input[type="date"]:focus { outline: none; border-color: #3794ff; }
  .hint { color: #888; font-size: 11px; }
</style>
