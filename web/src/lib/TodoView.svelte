<script>
  import TodoRepoItems from './TodoRepoItems.svelte';

  let { repos = [], onRescan } = $props();

  function loadState(key, fallback) {
    try { return JSON.parse(localStorage.getItem(key)) || fallback; }
    catch { return fallback; }
  }

  let collapsedRepos = $state(loadState('sauron-todo-repos', {}));

  function saveState() {
    localStorage.setItem('sauron-todo-repos', JSON.stringify(collapsedRepos));
  }

  function toggleRepo(root) {
    collapsedRepos[root] = !collapsedRepos[root];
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

  function totalItems(repo) {
    let count = 0;
    for (const p of repo.providers) {
      for (const item of (p.items || [])) {
        if (!item.done) count++;
      }
    }
    return count;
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
          <TodoRepoItems {repo} />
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

  .repo-count {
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
