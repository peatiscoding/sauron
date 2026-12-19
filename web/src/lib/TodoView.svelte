<script>
  let { repos = [], onRescan, onMarkDone } = $props();

  function loadState(key, fallback) {
    try { return JSON.parse(localStorage.getItem(key)) || fallback; }
    catch { return fallback; }
  }

  let collapsedRepos = $state(loadState('sauron-todo-repos', {}));
  let collapsedProviders = $state(loadState('sauron-todo-providers', {}));

  function saveState() {
    localStorage.setItem('sauron-todo-repos', JSON.stringify(collapsedRepos));
    localStorage.setItem('sauron-todo-providers', JSON.stringify(collapsedProviders));
  }

  function toggleRepo(root) {
    collapsedRepos[root] = !collapsedRepos[root];
    saveState();
  }

  function toggleProvider(key) {
    collapsedProviders[key] = !collapsedProviders[key];
    saveState();
  }

  function repoName(root) {
    return root.split('/').pop() || root;
  }

  function shortenPath(path) {
    const home = '/Users/' + path.split('/')[2];
    if (path.startsWith(home)) return '~' + path.slice(home.length);
    return path;
  }

  function providerKey(root, kind, name) {
    return `${root}::${kind}::${name}`;
  }

  function totalItems(repo) {
    let count = 0;
    for (const p of repo.providers) {
      for (const item of (p.items || [])) {
        if (!item.done) count++;
      }
    }
    return count;
  }

  function categoryClass(cat) {
    switch (cat) {
      case 'FIXME': return 'cat-fixme';
      default:      return 'cat-todo';
    }
  }

  async function markDone(root, provider, item) {
    await fetch('/api/todos/done', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        root,
        providerKind: provider.kind,
        providerName: provider.name,
        itemId: item.id,
      }),
    });
    onMarkDone?.();
  }

  async function markUndone(root, provider, item) {
    await fetch('/api/todos/undone', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        root,
        providerKind: provider.kind,
        providerName: provider.name,
        itemId: item.id,
      }),
    });
    onMarkDone?.();
  }

  function rescanRepo(root) {
    onRescan?.(root);
  }

  function rescanAll() {
    onRescan?.('');
  }
</script>

<div class="todo-view">
  <div class="todo-header">
    <h2>TODOs</h2>
    <span class="todo-count">{repos.reduce((s, r) => s + totalItems(r), 0)} items across {repos.length} repo{repos.length !== 1 ? 's' : ''}</span>
    <span class="spacer"></span>
    <button class="action-btn" onclick={rescanAll} title="Rescan all repos">Rescan All</button>
  </div>

  {#if repos.length === 0}
    <div class="empty">
      <p>No repos known yet.</p>
      <p class="hint">Open a file in nvim or run <code>:SauronTodos</code> to scan.</p>
    </div>
  {:else}
    {#each repos as repo}
      <div class="repo-group">
        <div class="repo-header" onclick={() => toggleRepo(repo.root)}>
          <span class="chevron" class:collapsed={collapsedRepos[repo.root]}></span>
          <span class="repo-name">{repoName(repo.root)}</span>
          <span class="repo-path">{shortenPath(repo.root)}</span>
          <span class="repo-count">{totalItems(repo)}</span>
          <button class="action-btn small" onclick={(e) => { e.stopPropagation(); rescanRepo(repo.root); }} title="Rescan this repo">Rescan</button>
        </div>

        {#if !collapsedRepos[repo.root]}
          {#each repo.providers as provider}
            {@const pk = providerKey(repo.root, provider.kind, provider.name)}
            {@const items = provider.items || []}
            <div class="provider-group">
              <div class="provider-header" onclick={() => toggleProvider(pk)}>
                <span class="chevron small" class:collapsed={collapsedProviders[pk]}></span>
                <span class="provider-kind badge">{provider.kind}</span>
                <span class="provider-name">{provider.name}</span>
                <span class="provider-count">{items.length}</span>
                {#if provider.error}
                  <span class="provider-error">{provider.error}</span>
                {/if}
              </div>

              {#if !collapsedProviders[pk] && items.length > 0}
                <div class="items">
                  {#each items as item}
                    <div class="todo-item" class:is-done={item.done}>
                      {#if item.done}
                        <button class="undone-btn" onclick={() => markUndone(repo.root, provider, item)} title="Mark as undone">✓</button>
                      {:else}
                        <button class="done-btn" onclick={() => markDone(repo.root, provider, item)} title="Mark as done"></button>
                      {/if}
                      <span class="cat-badge {categoryClass(item.category)}">{item.category}</span>
                      <span class="item-text">{item.text || item.context}</span>
                      <span class="item-loc">{item.file}:{item.line}</span>
                    </div>
                  {/each}
                </div>
              {/if}
            </div>
          {/each}
        {/if}
      </div>
    {/each}
  {/if}
</div>

<style>
  .todo-view {
    padding: 16px 24px;
    max-width: 960px;
    margin: 0 auto;
    width: 100%;
  }

  .todo-header {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 20px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--border);
  }

  .todo-header h2 {
    font-size: 18px;
    font-weight: 600;
    color: var(--text);
    margin: 0;
  }

  .todo-count {
    font-size: 12px;
    color: var(--text-muted);
    font-family: var(--font-mono);
  }

  .spacer { flex: 1; }

  .action-btn {
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 11px;
    height: 24px;
    padding: 0 10px;
    cursor: pointer;
    transition: color 0.15s, border-color 0.15s;
  }
  .action-btn:hover {
    color: var(--accent);
    border-color: var(--accent);
  }
  .action-btn.small {
    height: 20px;
    padding: 0 6px;
    font-size: 10px;
  }

  /* ── Repo group ──────────────────────────────────────────── */
  .repo-group {
    margin-bottom: 16px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .repo-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    background: var(--surface);
    cursor: pointer;
    user-select: none;
  }
  .repo-header:hover {
    background: var(--surface-2);
  }

  .repo-name {
    font-weight: 600;
    font-size: 14px;
    color: var(--text);
  }

  .repo-path {
    font-size: 11px;
    color: var(--text-muted);
    font-family: var(--font-mono);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex: 1;
    min-width: 0;
  }

  .repo-count, .provider-count {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 0 7px;
    font-size: 11px;
    font-family: var(--font-mono);
    color: var(--text-muted);
    flex-shrink: 0;
  }

  /* ── Chevron ─────────────────────────────────────────────── */
  .chevron {
    width: 0;
    height: 0;
    border-left: 5px solid var(--text-muted);
    border-top: 4px solid transparent;
    border-bottom: 4px solid transparent;
    transition: transform 0.15s;
    flex-shrink: 0;
  }
  .chevron:not(.collapsed) {
    transform: rotate(90deg);
  }
  .chevron.small {
    border-left-width: 4px;
    border-top-width: 3px;
    border-bottom-width: 3px;
  }

  /* ── Provider group ──────────────────────────────────────── */
  .provider-group {
    border-top: 1px solid var(--border);
  }

  .provider-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px 6px 24px;
    cursor: pointer;
    user-select: none;
    font-size: 12px;
  }
  .provider-header:hover {
    background: var(--surface);
  }

  .provider-name {
    color: var(--text);
    font-family: var(--font-mono);
    font-size: 12px;
  }

  .provider-error {
    color: var(--red);
    font-size: 11px;
  }

  .badge {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 4px;
    padding: 1px 6px;
    font-size: 10px;
    font-family: var(--font-mono);
    color: var(--accent);
    text-transform: uppercase;
  }

  /* ── TODO items ──────────────────────────────────────────── */
  .items {
    padding: 0;
  }

  .todo-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 5px 12px 5px 40px;
    border-top: 1px solid var(--border);
    font-size: 13px;
    line-height: 1.4;
  }
  .todo-item:hover {
    background: var(--surface);
  }

  .done-btn {
    width: 16px;
    height: 16px;
    border: 1.5px solid var(--border);
    border-radius: 3px;
    background: none;
    cursor: pointer;
    flex-shrink: 0;
    transition: border-color 0.15s, background 0.15s;
  }
  .done-btn:hover {
    border-color: var(--green);
    background: rgba(63, 185, 80, 0.15);
  }

  .undone-btn {
    width: 16px;
    height: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    color: var(--green);
    background: none;
    border: 1.5px solid var(--green);
    border-radius: 3px;
    cursor: pointer;
    flex-shrink: 0;
    padding: 0;
    transition: border-color 0.15s, color 0.15s;
  }
  .undone-btn:hover {
    border-color: var(--yellow);
    color: var(--yellow);
  }

  .is-done {
    opacity: 0.45;
  }

  .cat-badge {
    font-size: 10px;
    font-family: var(--font-mono);
    font-weight: 600;
    padding: 1px 5px;
    border-radius: 3px;
    flex-shrink: 0;
  }
  .cat-todo  { background: rgba(88, 166, 255, 0.15); color: var(--accent); }
  .cat-fixme { background: rgba(248, 81, 73, 0.15);  color: var(--red); }

  .item-text {
    color: var(--text);
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .item-loc {
    font-size: 11px;
    font-family: var(--font-mono);
    color: var(--text-muted);
    flex-shrink: 0;
    white-space: nowrap;
  }

  /* ── Empty state ─────────────────────────────────────────── */
  .empty {
    text-align: center;
    color: var(--text-muted);
    padding: 48px 16px;
  }
  .empty p { margin: 4px 0; }
  .hint {
    font-size: 13px;
    opacity: 0.6;
  }
  .hint code {
    background: var(--surface-2);
    border: 1px solid var(--border);
    padding: 1px 5px;
    border-radius: 3px;
    font-family: var(--font-mono);
    font-size: 12px;
    color: var(--accent);
  }
</style>
