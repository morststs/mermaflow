<script>
  let { repo = $bindable(), loading = false, onList } = $props();

  // URL から SSH / HTTP を判定する（バックエンドの isSSHURL と同じ規則）。
  let isSSH = $derived.by(() => {
    const u = (repo.url || '').trim();
    if (u.startsWith('ssh://')) return true;
    if (u.startsWith('http://') || u.startsWith('https://')) return false;
    const at = u.indexOf('@');
    return at > 0 && u.slice(at + 1).includes(':');
  });

  // プロトコルが変わったら authType の既定を合わせる。
  $effect(() => {
    if (isSSH) {
      if (!['sshKey', 'sshPassword', 'sshAgent'].includes(repo.authType)) {
        repo.authType = 'sshKey';
      }
    } else {
      if (!['http', 'none'].includes(repo.authType)) {
        repo.authType = 'http';
      }
    }
  });

  function submit(e) {
    e.preventDefault();
    onList?.();
  }
</script>

<form class="form" onsubmit={submit}>
  <label class="field">
    <span>リポジトリ URL</span>
    <input
      type="text"
      bind:value={repo.url}
      placeholder="git@github.com:owner/repo.git または https://github.com/owner/repo.git"
      autocomplete="off"
      spellcheck="false"
    />
    <small class="hint">{isSSH ? 'SSH として認識' : 'HTTP(S) として認識'}</small>
  </label>

  <label class="field">
    <span>認証方式</span>
    {#if isSSH}
      <select bind:value={repo.authType}>
        <option value="sshKey">SSH 秘密鍵</option>
        <option value="sshPassword">SSH パスワード</option>
        <option value="sshAgent">ssh-agent</option>
      </select>
    {:else}
      <select bind:value={repo.authType}>
        <option value="http">ユーザー名 / パスワード（トークン）</option>
        <option value="none">認証なし（公開リポジトリ）</option>
      </select>
    {/if}
  </label>

  {#if isSSH && repo.authType === 'sshKey'}
    <label class="field">
      <span>秘密鍵ファイルのパス</span>
      <input type="text" bind:value={repo.keyPath} placeholder="~/.ssh/id_ed25519（空なら既定鍵を試行）" spellcheck="false" />
    </label>
    <label class="field">
      <span>または 秘密鍵の内容を貼り付け</span>
      <textarea bind:value={repo.keyData} rows="3" placeholder="-----BEGIN OPENSSH PRIVATE KEY----- ..." spellcheck="false"></textarea>
    </label>
    <label class="field">
      <span>パスフレーズ（任意）</span>
      <input type="password" bind:value={repo.passphrase} autocomplete="off" />
    </label>
  {/if}

  {#if isSSH && repo.authType === 'sshPassword'}
    <label class="field">
      <span>SSH パスワード</span>
      <input type="password" bind:value={repo.password} autocomplete="off" />
    </label>
  {/if}

  {#if !isSSH && repo.authType === 'http'}
    <label class="field">
      <span>ユーザー名</span>
      <input type="text" bind:value={repo.username} autocomplete="off" spellcheck="false" />
    </label>
    <label class="field">
      <span>パスワード / アクセストークン</span>
      <input type="password" bind:value={repo.password} autocomplete="off" />
    </label>
  {/if}

  {#if isSSH}
    <label class="check">
      <input type="checkbox" bind:checked={repo.insecure} />
      <span>ホスト鍵チェックをスキップ（未知ホストを許可）</span>
    </label>
  {/if}

  <button class="primary" type="submit" disabled={loading || !repo.url.trim()}>
    {loading ? '取得中…' : 'ブランチ一覧を取得'}
  </button>
</form>

<style>
  .form { display: flex; flex-direction: column; gap: 12px; }
  .field { display: flex; flex-direction: column; gap: 4px; font-size: 13px; color: #ccc; }
  .field span { font-weight: 600; }
  input[type="text"], input[type="password"], select, textarea {
    background: #1e1e1e;
    color: #e0e0e0;
    border: 1px solid #3c3c3c;
    border-radius: 5px;
    padding: 7px 9px;
    font-size: 13px;
    font-family: inherit;
  }
  textarea { resize: vertical; font-family: "Consolas", monospace; }
  input:focus, select:focus, textarea:focus { outline: none; border-color: #3794ff; }
  .hint { color: #888; font-size: 11px; }
  .check { display: flex; align-items: center; gap: 8px; font-size: 12px; color: #bbb; }
  .primary {
    margin-top: 4px;
    background: #0e639c;
    color: #fff;
    border: none;
    border-radius: 5px;
    padding: 9px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }
  .primary:hover:not(:disabled) { background: #1177bb; }
  .primary:disabled { opacity: 0.5; cursor: not-allowed; }
</style>
