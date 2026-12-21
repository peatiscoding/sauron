<script>
  let { repo, storagePrefix = '', highlightFile = '' } = $props();

  function loadState(key, fallback) {
    try { return JSON.parse(localStorage.getItem(key)) || fallback; }
    catch { return fallback; }
  }

  const provKey = storagePrefix ? `sauron-todo-providers-${storagePrefix}` : 'sauron-todo-providers';
  let collapsedProviders = $state(loadState(provKey, {}));

  function saveState() {
    localStorage.setItem(provKey, JSON.stringify(collapsedProviders));
  }

  function toggleProvider(key) {
    collapsedProviders[key] = !collapsedProviders[key];
    saveState();
  }

  function providerKey(root, kind, name) {
    return `${root}::${kind}::${name}`;
  }

  function categoryClass(cat) {
    switch (cat) {
      case 'FIXME': return 'cat-fixme';
      default:      return 'cat-todo';
    }
  }

  function sortedItems(items) {
    if (!highlightFile) return items;
    return [...items].sort((a, b) => {
      const aMatch = a.file === highlightFile ? 0 : 1;
      const bMatch = b.file === highlightFile ? 0 : 1;
      return aMatch - bMatch;
    });
  }

  async function markDone(provider, item) {
    await fetch('/api/todos/done', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        root: repo.root,
        providerKind: provider.kind,
        providerName: provider.name,
        itemId: item.id,
      }),
    });
  }

  async function markUndone(provider, item) {
    await fetch('/api/todos/undone', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        root: repo.root,
        providerKind: provider.kind,
        providerName: provider.name,
        itemId: item.id,
      }),
    });
  }
</script>

{#each repo.providers as provider}
  {@const pk = providerKey(repo.root, provider.kind, provider.name)}
  {@const items = provider.items || []}
  <div class="provider-group">
    <div class="provider-header" onclick={() => toggleProvider(pk)}>
      <span class="chevron" class:collapsed={collapsedProviders[pk]}></span>
      <span class="provider-kind badge">{provider.kind}</span>
      <span class="provider-name">{provider.name}</span>
      <span class="provider-count">{items.length}</span>
      {#if provider.error}
        <span class="provider-error">{provider.error}</span>
      {/if}
    </div>

    {#if !collapsedProviders[pk] && items.length > 0}
      <div class="items">
        {#each sortedItems(items) as item}
          <div class="todo-item" class:is-done={item.done} class:is-highlighted={highlightFile && item.file === highlightFile}>
            {#if item.done}
              <button class="undone-btn" onclick={() => markUndone(provider, item)} title="Mark as undone">✓</button>
            {:else}
              <button class="done-btn" onclick={() => markDone(provider, item)} title="Mark as done"></button>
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

<style>
  /* ── Provider group ──────────────────────────────────────── */
  .provider-group {
    border-top: 1px solid var(--border);
  }

  .provider-header {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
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

  .provider-count {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 0 7px;
    font-size: 11px;
    font-family: var(--font-mono);
    color: var(--text-muted);
    flex-shrink: 0;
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

  /* ── TODO items ──────────────────────────────────────────── */
  .items {
    padding: 0;
  }

  .todo-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 5px 12px 5px 24px;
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

  .is-highlighted {
    background: rgba(88, 166, 255, 0.06);
    border-left: 2px solid var(--accent);
    padding-left: 22px;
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
</style>
