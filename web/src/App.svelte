<script>
  import { onMount, tick } from 'svelte';
  import { marked } from 'marked';
  import hljs from 'highlight.js';
  import MarkdownView from './lib/MarkdownView.svelte';
  import OpenAPIView from './lib/OpenAPIView.svelte';
  import JSONView from './lib/JSONView.svelte';
  import PklView from './lib/PklView.svelte';
  import SauronEye from './lib/SauronEye.svelte';
  import TodoView from './lib/TodoView.svelte';
  import TodoRepoItems from './lib/TodoRepoItems.svelte';

  let connected   = $state(false);
  let content     = $state('');
  let filetype    = $state('');
  let filename    = $state('');
  let filepath    = $state('');
  let gitStatus   = $state('');
  let anchorRatio = $state(null);
  let viewEl;
  let markdownView;

  // ── Page navigation ────────────────────────────────────
  let activePage = $state('preview'); // 'preview' | 'todos'
  let todoRepos  = $state([]);

  // ── Preview TODO panel ─────────────────────────────────
  let todoPanelOpen = $state(localStorage.getItem('sauron-todo-panel') !== 'false');
  $effect(() => { localStorage.setItem('sauron-todo-panel', todoPanelOpen); });

  let focusedRepo = $derived.by(() => {
    if (!filepath) return null;
    return todoRepos.find(r => filepath.startsWith(r.root));
  });

  let relativeFile = $derived.by(() => {
    if (!focusedRepo || !filepath) return '';
    const rel = filepath.slice(focusedRepo.root.length);
    return rel.startsWith('/') ? rel.slice(1) : rel;
  });

  let panelRepos = $derived(focusedRepo ? [focusedRepo] : []);

  let panelTodoCount = $derived.by(() => {
    if (!focusedRepo) return 0;
    return focusedRepo.providers.reduce((s, p) => s + (p.items || []).filter(i => !i.done).length, 0);
  });

  let panelRepoName = $derived(focusedRepo ? (focusedRepo.root.split('/').pop() || focusedRepo.root) : '');

  // ── Theme ──────────────────────────────────────────────
  function getInitialTheme() {
    const stored = localStorage.getItem('depict-theme');
    if (stored === 'light' || stored === 'dark') return stored;
    return window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
  }
  let theme = $state(getInitialTheme());
  $effect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('depict-theme', theme);
  });
  $effect(() => {
    document.title = content ? `S - ${filename}` : 'Sauron';
  });

  // ── Dynamic favicon ────────────────────────────────────
  const eyeShards = [
    '18.5,3.1 21.5,3.1 20,15',    '22.9,3.2 25.8,4 21.3,15.2',
    '27.2,4.6 29.7,6.1 22.5,15.7','30.9,7 33,9.1 23.5,16.5',
    '33.9,10.3 35.4,12.8 24.3,17.5','36,14.2 36.7,17 24.8,18.7',
    '36.9,18.5 36.9,21.5 25,20',  '36.7,23 36,25.8 24.8,21.3',
    '35.4,27.2 33.9,29.7 24.3,22.5','33,30.9 30.9,33 23.5,23.5',
    '29.7,33.9 27.2,35.4 22.5,24.3','25.8,36 22.9,36.7 21.3,24.8',
    '21.5,36.9 18.5,36.9 20,25',  '17.1,36.7 14.2,36 18.7,24.8',
    '12.8,35.4 10.3,33.9 17.5,24.3','9.1,33 7,30.9 16.5,23.5',
    '6.1,29.7 4.6,27.2 15.7,22.5','4,25.8 3.2,22.9 15.2,21.3',
    '3.1,21.5 3.1,18.5 15,20',    '3.2,17.1 4,14.2 15.2,18.7',
    '4.6,12.8 6.1,10.3 15.7,17.5','7,9.1 9.1,7 16.5,16.5',
    '10.3,6.1 12.8,4.6 17.5,15.7','14.2,4 17.1,3.2 18.7,15.2',
  ];
  function buildFaviconSvg(open) {
    const polys = eyeShards.map((pts, i) =>
      `<polygon points="${pts}" fill="${i % 2 ? '#ff4400' : '#bb0000'}"/>`
    ).join('');
    const pupil = `<ellipse cx="20" cy="20" rx="2.3" ry="9.8" fill="#050000"/>` +
      `<ellipse cx="20" cy="20" rx="3.1" ry="10.5" fill="none" stroke="#ffe066" stroke-width="1.1"/>`;
    const scaleY = open ? 1 : 0.05;
    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 40 40">` +
      `<g transform="translate(20,20) scale(1,${scaleY}) translate(-20,-20)">` +
      `${polys}${pupil}</g></svg>`;
  }
  $effect(() => {
    const el = document.getElementById('favicon');
    if (el) el.href = 'data:image/svg+xml,' + encodeURIComponent(buildFaviconSvg(connected));
  });
  function toggleTheme() { theme = theme === 'dark' ? 'light' : 'dark'; }

  let userToggledPage = false;

  function handleKeydown(e) {
    if ((e.metaKey || e.ctrlKey) && e.key === '/') {
      e.preventDefault();
      todoPanelOpen = !todoPanelOpen;
    }
  }

  onMount(() => { connect(); });

  function scrollToRatio(ratio) {
    if (!viewEl) return;
    tick().then(() => {
      viewEl.scrollTo({
        top: Math.min(1, Math.max(0, ratio)) * (viewEl.scrollHeight - viewEl.clientHeight),
        behavior: 'smooth',
      });
    });
  }

  async function exportPDF() {
    if (markdownView?.awaitRender) await markdownView.awaitRender();
    window.print();
  }

  function downloadSource() {
    const mimeMap = {
      yaml: 'application/yaml',
      json: 'application/json',
      markdown: 'text/markdown',
      mdx: 'text/markdown',
      pkl: 'text/plain',
    };
    const fallbackName = {
      yaml: 'spec.yaml',
      json: 'data.json',
      markdown: 'document.md',
      mdx: 'document.mdx',
      pkl: 'config.pkl',
    };
    const blob = new Blob([content], { type: mimeMap[filetype] || 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename || fallbackName[filetype] || 'file.txt';
    a.click();
    URL.revokeObjectURL(url);
  }

  async function exportHTML() {
    if (markdownView?.awaitRender) await markdownView.awaitRender();

    // Gather all stylesheets into inline styles
    const styles = [...document.styleSheets].map(sheet => {
      try { return [...sheet.cssRules].map(r => r.cssText).join('\n'); }
      catch (_) { return ''; }
    }).join('\n');

    const rendered = viewEl?.innerHTML || '';
    const baseName = (filename || 'export').replace(/\.[^.]+$/, '');

    const html = `<!DOCTYPE html>
<html data-theme="${theme}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${baseName}</title>
<style>${styles}</style>
</head>
<body>
<div id="app"><main class="view" style="overflow:visible;height:auto;">${rendered}</main></div>
</body>
</html>`;

    const blob = new Blob([html], { type: 'text/html' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${baseName}.html`;
    a.click();
    URL.revokeObjectURL(url);
  }

  // ── ZIP export (bundle linked documents) ────────────────
  async function exportZip() {
    if (markdownView?.awaitRender) await markdownView.awaitRender();

    const JSZip = (await import('jszip')).default;
    const zip = new JSZip();

    // Gather all stylesheets
    const styles = [...document.styleSheets].map(sheet => {
      try { return [...sheet.cssRules].map(r => r.cssText).join('\n'); }
      catch (_) { return ''; }
    }).join('\n');

    const baseName = (filename || 'export').replace(/\.[^.]+$/, '');
    const dir = filepath.substring(0, filepath.lastIndexOf('/') + 1);

    const visited = new Set();
    const imageMap = new Map();        // apiUrl -> zipRelPath
    const pathToZip = new Map();       // absPath -> zipRelPath
    const docQueue = [];               // { absPath, ext }

    // Resolve relative path against a directory
    function resolvePath(baseDir, rel) {
      const parts = (baseDir + rel).split('/');
      const resolved = [];
      for (const p of parts) {
        if (p === '..') resolved.pop();
        else if (p !== '.' && p !== '') resolved.push(p);
      }
      return '/' + resolved.join('/');
    }

    // Get zip-relative path from absolute path
    function toZipPath(absPath) {
      if (absPath.startsWith(dir)) return absPath.slice(dir.length);
      return absPath.split('/').pop();
    }

    // Render markdown source to HTML body string
    function renderMarkdownBody(src) {
      const renderer = new marked.Renderer();
      renderer.code = ({ text, lang }) => {
        if (lang && hljs.getLanguage(lang)) {
          return `<pre><code class="hljs language-${lang}">${hljs.highlight(text, { language: lang }).value}</code></pre>`;
        }
        return `<pre><code class="hljs">${hljs.highlightAuto(text).value}</code></pre>`;
      };
      return marked.parse(src, { renderer, breaks: true, gfm: true });
    }

    // Wrap HTML body in a standalone page
    function wrapHTML(body, title) {
      return `<!DOCTYPE html>
<html data-theme="${theme}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${title}</title>
<style>${styles}</style>
</head>
<body>
<div id="app"><main class="view" style="overflow:visible;height:auto;">
<article class="markdown">${body}</article>
</main></div>
</body>
</html>`;
    }

    // Scan HTML string for local links and images
    function scanLinks(htmlStr, docDir) {
      const parser = new DOMParser();
      const doc = parser.parseFromString(`<div>${htmlStr}</div>`, 'text/html');
      const links = [];

      for (const a of doc.querySelectorAll('a[href]')) {
        const href = a.getAttribute('href');
        if (!href || href.startsWith('http') || href.startsWith('//') ||
            href.startsWith('#') || href.startsWith('data:') || href.startsWith('mailto:')) continue;

        const ext = (href.split('.').pop() || '').toLowerCase().split('?')[0];
        const isDoc = ['md', 'mdx', 'yaml', 'yml', 'json', 'pkl'].includes(ext);
        if (!isDoc) continue;

        const absPath = resolvePath(docDir, href);
        if (!visited.has(absPath)) {
          links.push({ href, absPath, ext });
        }
      }

      // Collect images
      for (const img of doc.querySelectorAll('img[src]')) {
        const src = img.getAttribute('src') || '';
        if (src.startsWith('/api/image?path=') && !imageMap.has(src)) {
          const imgPath = decodeURIComponent(new URL(src, location.origin).searchParams.get('path'));
          imageMap.set(src, 'images/' + imgPath.split('/').pop());
        }
      }

      return links;
    }

    // Fetch file content from backend
    async function fetchFile(absPath) {
      const resp = await fetch(`/api/file?path=${encodeURIComponent(absPath)}`);
      if (!resp.ok) return null;
      return resp.json();
    }

    // --- 1. Process main document ---
    visited.add(filepath);
    pathToZip.set(filepath, 'index.html');
    const mainBody = viewEl?.innerHTML || '';
    let queue = scanLinks(mainBody, dir);

    // --- 2. BFS: collect all linked documents ---
    const collected = []; // { zipName, content, isHtml }

    while (queue.length > 0) {
      const nextQueue = [];
      for (const { absPath, ext } of queue) {
        if (visited.has(absPath)) continue;
        visited.add(absPath);

        const file = await fetchFile(absPath);
        if (!file) continue;

        const relZip = toZipPath(absPath);
        const isMd = ext === 'md' || ext === 'mdx';

        if (isMd) {
          const htmlName = relZip.replace(/\.(md|mdx)$/, '.html');
          pathToZip.set(absPath, htmlName);
          const body = renderMarkdownBody(file.content);
          const title = file.filename.replace(/\.[^.]+$/, '');
          collected.push({ zipName: htmlName, content: body, isHtml: true, title });

          // Recurse into linked doc
          const docDir = absPath.substring(0, absPath.lastIndexOf('/') + 1);
          nextQueue.push(...scanLinks(body, docDir));
        } else {
          // yaml, json, pkl — include as source
          pathToZip.set(absPath, relZip);
          collected.push({ zipName: relZip, content: file.content, isHtml: false });
        }
      }
      queue = nextQueue;
    }

    // --- 3. Fetch images ---
    const imageBlobs = [];
    for (const [apiUrl, relPath] of imageMap) {
      try {
        const resp = await fetch(apiUrl);
        if (resp.ok) imageBlobs.push({ relPath, blob: await resp.blob() });
      } catch (_) {}
    }

    // --- 4. Rewrite links in HTML ---
    function rewriteLinks(html, docDir) {
      // Rewrite image srcs
      for (const [apiUrl, relPath] of imageMap) {
        html = html.replaceAll(apiUrl.replace(/&/g, '&amp;'), relPath);
        html = html.replaceAll(apiUrl, relPath);
      }
      // Rewrite document links: resolve and map to zip paths
      html = html.replace(/href="([^"]+)"/g, (match, href) => {
        if (href.startsWith('http') || href.startsWith('//') ||
            href.startsWith('#') || href.startsWith('data:') || href.startsWith('mailto:')) return match;

        const ext = (href.split('.').pop() || '').toLowerCase().split('?')[0];
        if (!['md', 'mdx', 'yaml', 'yml', 'json', 'pkl'].includes(ext)) return match;

        const absPath = resolvePath(docDir, href);
        const zipName = pathToZip.get(absPath);
        if (zipName) return `href="${zipName}"`;
        return match;
      });
      return html;
    }

    // Main document
    const mainHtml = rewriteLinks(mainBody, dir);
    zip.file('index.html', wrapHTML(mainHtml, baseName));

    // Linked documents
    for (const doc of collected) {
      if (doc.isHtml) {
        // Find this doc's directory for link resolution
        let docDir = dir;
        for (const [abs, zp] of pathToZip) {
          if (zp === doc.zipName) {
            docDir = abs.substring(0, abs.lastIndexOf('/') + 1);
            break;
          }
        }
        const rewritten = rewriteLinks(doc.content, docDir);
        zip.file(doc.zipName, wrapHTML(rewritten, doc.title || doc.zipName));
      } else {
        zip.file(doc.zipName, doc.content);
      }
    }

    // Images
    for (const { relPath, blob } of imageBlobs) {
      zip.file(relPath, blob);
    }

    // --- 5. Download zip ---
    const blob = await zip.generateAsync({ type: 'blob' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${baseName}.zip`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function connect() {
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const ws = new WebSocket(`${proto}//${location.host}/ws`);

    ws.onopen  = () => { connected = true; };
    ws.onclose = () => { connected = false; setTimeout(connect, 2000); };
    ws.onerror = () => ws.close();
    ws.onmessage = (e) => {
      try {
        const msg = JSON.parse(e.data);
        if (msg.type === 'focus') {
          if (msg.filename !== filename) anchorRatio = null;
          content   = msg.content;
          filetype  = msg.filetype;
          filename  = msg.filename;
          filepath  = msg.filepath || '';
          gitStatus = msg.gitStatus || '';
          if (anchorRatio !== null) scrollToRatio(anchorRatio);
          if (msg.filename !== filename || !userToggledPage) {
            userToggledPage = false;
            const todoFiles = new Set(['TODO', 'TODO.md', 'todo', 'todo.md']);
            const renderableTypes = new Set(['markdown', 'mdx', 'yaml', 'json', 'pkl']);
            if (todoFiles.has(msg.filename) || !renderableTypes.has(msg.filetype)) {
              activePage = 'todos';
            } else {
              activePage = 'preview';
            }
          }
        }
        if (msg.type === 'anchor') {
          anchorRatio = msg.line / msg.total;
          scrollToRatio(anchorRatio);
        }
        if (msg.type === 'todos') {
          let repos = msg.repos || [];
          if (msg.lastFocus) {
            repos.sort((a, b) => (a.root === msg.lastFocus ? -1 : b.root === msg.lastFocus ? 1 : 0));
          }
          todoRepos = repos;
        }
      } catch (_) {}
    };
  }

  function requestTodoScan(root) {
    fetch('/api/todos/scan', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ root: root || '' }),
    });
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="layout">
  <header class="statusbar">
    <!-- Page tabs -->
    <nav class="page-tabs">
      <button class="tab" class:active={activePage === 'preview'} onclick={() => { userToggledPage = true; activePage = 'preview'; }}>Preview</button>
      <button class="tab" class:active={activePage === 'todos'} onclick={() => { userToggledPage = true; activePage = 'todos'; }}>
        TODOs
        {#if todoRepos.length > 0}
          {@const todoTotal = todoRepos.reduce((s, r) => s + r.providers.reduce((ps, p) => ps + (p.items || []).length, 0), 0)}
          {#if todoTotal > 0}
            <span class="tab-count">{todoTotal}</span>
          {/if}
        {/if}
      </button>
    </nav>

    <span class="tab-divider"></span>

    {#if activePage === 'preview'}
      <span class="fname">{filename || 'No file focused'}</span>
      {#if filetype}
        <span class="badge">{filetype}</span>
      {/if}
      {#if gitStatus}
        <span class="badge git-badge git-{gitStatus}">{gitStatus}</span>
      {/if}
    {/if}

    <span class="spacer"></span>

    {#if activePage === 'preview' && content}
      <button class="pdf-btn" onclick={downloadSource} title="Download {filetype.toUpperCase()}">⬇ {filetype.toUpperCase()}</button>
      <button class="pdf-btn" onclick={exportHTML} title="Export to HTML">⬇ HTML</button>
      {#if filetype === 'markdown' || filetype === 'mdx'}
        <button class="pdf-btn" onclick={exportZip} title="Export as ZIP archive (includes linked documents)">⬇ ZIP</button>
      {/if}
      <button class="pdf-btn" onclick={exportPDF} title="Export to PDF">⬇ PDF</button>
    {/if}
    <button class="theme-btn" onclick={toggleTheme}
            title={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
            aria-label={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}>
      {#if theme === 'dark'}
        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24"
             fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="4"/>
          <line x1="12" y1="2" x2="12" y2="4"/><line x1="12" y1="20" x2="12" y2="22"/>
          <line x1="2" y1="12" x2="4" y2="12"/><line x1="20" y1="12" x2="22" y2="12"/>
          <line x1="4.93" y1="4.93" x2="6.34" y2="6.34"/><line x1="17.66" y1="17.66" x2="19.07" y2="19.07"/>
          <line x1="4.93" y1="19.07" x2="6.34" y2="17.66"/><line x1="17.66" y1="6.34" x2="19.07" y2="4.93"/>
        </svg>
      {:else}
        <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24"
             fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"/>
        </svg>
      {/if}
    </button>
    <span class="brand"><SauronEye open={connected} /> SAURON</span>
  </header>

  <main class="view" bind:this={viewEl}>
    {#if activePage === 'todos'}
      <TodoView repos={todoRepos} onRescan={requestTodoScan} />
    {:else if !content}
      <div class="idle">
        <span class="eye">◉</span>
        <p>Watching for file focus…</p>
        <p class="hint">
          Open a <code>.md</code>, <code>.mdx</code>, <code>.yaml</code>, <code>.json</code>, or <code>.pkl</code> in nvim,
          or let Claude edit a file.
        </p>
      </div>
    {:else if filetype === 'markdown' || filetype === 'mdx'}
      <MarkdownView {content} {filepath} {theme} {filetype} bind:this={markdownView} />
    {:else if filetype === 'yaml'}
      <OpenAPIView {content} />
    {:else if filetype === 'json'}
      <JSONView {content} />
    {:else if filetype === 'pkl'}
      <PklView {content} />
    {:else}
      <pre class="raw">{content}</pre>
    {/if}
  </main>

  {#if activePage === 'preview'}
    <button class="todo-panel-toggle" class:has-items={panelTodoCount > 0} onclick={() => todoPanelOpen = !todoPanelOpen} title="Toggle TODO panel">
      TODOs
      {#if panelTodoCount > 0}
        <span class="toggle-count">{panelTodoCount}</span>
      {/if}
    </button>

    {#if todoPanelOpen}
      <div class="todo-panel-overlay" onclick={() => todoPanelOpen = false}></div>
      <aside class="todo-panel">
        <div class="todo-panel-header">
          <span class="todo-panel-title">TODOs : {panelRepoName}</span>
          <span class="todo-panel-spacer"></span>
          <button class="todo-panel-rescan" onclick={() => focusedRepo && requestTodoScan(focusedRepo.root)}>Rescan</button>
          <button class="todo-panel-close" onclick={() => todoPanelOpen = false}>✕</button>
        </div>
        <div class="todo-panel-body">
          {#if focusedRepo}
            <TodoRepoItems repo={focusedRepo} storagePrefix="panel" highlightFile={relativeFile} />
          {:else}
            <div class="todo-panel-empty">No repo focused</div>
          {/if}
        </div>
      </aside>
    {/if}
  {/if}
</div>

<style>
  .layout {
    height: 100vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  /* ── Status bar ─────────────────────────────────────────── */
  .statusbar {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 5px 16px;
    background: var(--surface);
    border-bottom: 1px solid var(--border);
    font-size: 12px;
    flex-shrink: 0;
    user-select: none;
  }

  /* ── Theme toggle button ────────────────────────────────── */
  .theme-btn {
    background:      none;
    border:          1px solid var(--border);
    border-radius:   4px;
    color:           var(--text-muted);
    width:           24px;
    height:          22px;
    display:         flex;
    align-items:     center;
    justify-content: center;
    padding:         0;
    cursor:          pointer;
    flex-shrink:     0;
    transition:      color 0.15s, border-color 0.15s;
  }
  .theme-btn:hover {
    color:        var(--accent);
    border-color: var(--accent);
  }

  /* ── Page tabs ───────────────────────────────────────────── */
  .page-tabs {
    display: flex;
    gap: 2px;
  }

  .tab {
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 500;
    padding: 2px 10px 4px;
    cursor: pointer;
    transition: color 0.15s, border-color 0.15s;
    display: flex;
    align-items: center;
    gap: 5px;
  }
  .tab:hover {
    color: var(--text);
  }
  .tab.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
  }

  .tab-count {
    background: var(--accent);
    color: var(--bg);
    font-size: 9px;
    font-weight: 700;
    border-radius: 8px;
    padding: 0 5px;
    min-width: 16px;
    text-align: center;
    line-height: 15px;
  }

  .tab-divider {
    width: 1px;
    height: 14px;
    background: var(--border);
    margin: 0 6px;
    flex-shrink: 0;
  }

  .fname {
    font-family: var(--font-mono);
    color: var(--text);
    font-size: 12px;
  }

  .badge {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 4px;
    padding: 1px 7px;
    font-size: 11px;
    color: var(--accent);
    font-family: var(--font-mono);
  }

  .git-badge {
    color: var(--text-muted);
    border-color: var(--border);
  }
  .git-staged    { color: var(--green);  border-color: var(--green);  }
  .git-modified  { color: var(--yellow); border-color: var(--yellow); }
  .git-untracked { color: var(--text-muted); border-color: var(--border); }

  .spacer { flex: 1; }

  .brand {
    display:     flex;
    align-items: center;
    gap:         6px;
    font-size:   11px;
    font-weight: 700;
    letter-spacing: 3px;
    color:       var(--text-muted);
    opacity:     0.4;
  }

  /* ── Main view ──────────────────────────────────────────── */
  .view {
    flex: 1;
    overflow: auto;
  }

  /* ── Idle state ─────────────────────────────────────────── */
  .idle {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    gap: 10px;
    color: var(--text-muted);
    text-align: center;
  }

  .eye {
    font-size: 48px;
    opacity: 0.15;
    display: block;
    margin-bottom: 8px;
  }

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

  /* ── PDF export button ──────────────────────────────────── */
  .pdf-btn {
    background:    none;
    border:        1px solid var(--border);
    border-radius: 4px;
    color:         var(--text-muted);
    font-family:   var(--font-mono);
    font-size:     11px;
    height:        22px;
    padding:       0 8px;
    cursor:        pointer;
    transition:    color 0.15s, border-color 0.15s;
    flex-shrink:   0;
  }
  .pdf-btn:hover {
    color:         var(--accent);
    border-color:  var(--accent);
  }

  /* ── TODO panel toggle button ────────────────────────────── */
  .todo-panel-toggle {
    position:      fixed;
    right:         0;
    top:           50%;
    transform:     translateY(-50%);
    writing-mode:  vertical-rl;
    background:    var(--surface);
    border:        1px solid var(--border);
    border-right:  none;
    border-radius: 6px 0 0 6px;
    color:         var(--text-muted);
    font-family:   var(--font-mono);
    font-size:     11px;
    font-weight:   500;
    padding:       10px 5px;
    cursor:        pointer;
    display:       flex;
    align-items:   center;
    gap:           6px;
    z-index:       100;
    transition:    color 0.15s, border-color 0.15s, background 0.15s;
  }
  .todo-panel-toggle:hover {
    color:      var(--accent);
    border-color: var(--accent);
  }
  .todo-panel-toggle.has-items {
    color: var(--accent);
  }
  .toggle-count {
    writing-mode:  horizontal-tb;
    background:    var(--accent);
    color:         var(--bg);
    font-size:     9px;
    font-weight:   700;
    border-radius: 8px;
    padding:       0 5px;
    min-width:     16px;
    text-align:    center;
    line-height:   15px;
  }

  /* ── TODO panel overlay ─────────────────────────────────── */
  .todo-panel-overlay {
    position:   fixed;
    inset:      0;
    background: rgba(0, 0, 0, 0.3);
    z-index:    199;
  }

  /* ── TODO panel ─────────────────────────────────────────── */
  .todo-panel {
    position:      fixed;
    right:         0;
    top:           0;
    bottom:        0;
    width:         calc(100vw - 240px);
    background:    var(--bg);
    border-left:   1px solid var(--border);
    z-index:       200;
    display:       flex;
    flex-direction: column;
    box-shadow:    -4px 0 16px rgba(0, 0, 0, 0.15);
  }
  .todo-panel-header {
    display:       flex;
    align-items:   center;
    justify-content: space-between;
    padding:       10px 14px;
    border-bottom: 1px solid var(--border);
    background:    var(--surface);
    flex-shrink:   0;
  }
  .todo-panel-title {
    font-family:   var(--font-mono);
    font-size:     13px;
    font-weight:   600;
    color:         var(--text);
  }
  .todo-panel-spacer { flex: 1; }
  .todo-panel-rescan {
    background:    none;
    border:        1px solid var(--border);
    border-radius: 4px;
    color:         var(--text-muted);
    font-family:   var(--font-mono);
    font-size:     10px;
    height:        20px;
    padding:       0 8px;
    cursor:        pointer;
    transition:    color 0.15s, border-color 0.15s;
  }
  .todo-panel-rescan:hover {
    color:        var(--accent);
    border-color: var(--accent);
  }
  .todo-panel-close {
    background:    none;
    border:        none;
    color:         var(--text-muted);
    font-size:     14px;
    cursor:        pointer;
    padding:       2px 6px;
    border-radius: 3px;
    transition:    color 0.15s, background 0.15s;
  }
  .todo-panel-close:hover {
    color:      var(--text);
    background: var(--surface-2);
  }
  .todo-panel-body {
    flex:     1;
    overflow: auto;
  }
  .todo-panel-empty {
    text-align:  center;
    color:       var(--text-muted);
    padding:     48px 16px;
    font-size:   13px;
  }

  /* ── Print layout ───────────────────────────────────────── */
  @media print {
    .statusbar { display: none; }
    .layout    { height: auto; overflow: visible; }
    .view      { overflow: visible; height: auto; flex: none; }
    .todo-panel-toggle, .todo-panel-overlay, .todo-panel { display: none; }
  }

  /* ── Raw fallback ───────────────────────────────────────── */
  .raw {
    padding: 24px;
    font-family: var(--font-mono);
    font-size: 13px;
    color: var(--text);
    white-space: pre-wrap;
    word-break: break-word;
    line-height: 1.6;
  }
</style>
