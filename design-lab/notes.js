/* Design lab feedback button. The same on every page and independent of it:
   it lives in a shadow root, so no page style reaches it, and it writes to the
   shared feedback.json through serve.py (POST /api/notes). */
(() => {
  if (window.__labNotes) return
  window.__labNotes = true

  const page = decodeURIComponent(location.pathname.split('/').pop() || 'index.html')
  const title = document.title
  const host = document.createElement('div')
  host.setAttribute('data-lab-notes', '')
  host.style.cssText = 'position:fixed;top:14px;right:14px;z-index:2147483647'
  const root = host.attachShadow({ mode: 'open' })

  root.innerHTML = `
  <style>
    :host { all: initial; }
    * { box-sizing: border-box; font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif; }
    .btn { display: inline-flex; align-items: center; gap: 8px; height: 40px; padding: 0 14px 0 12px; border: 0; border-radius: 999px;
      background: #111; color: #fff; font: 600 14px/1 inherit; cursor: pointer; box-shadow: 0 6px 20px rgba(0,0,0,.28); }
    .btn:hover { background: #2a2a2a; }
    .btn:focus-visible, button:focus-visible, textarea:focus-visible { outline: 2px solid #ffcc00; outline-offset: 2px; }
    .btn svg { width: 16px; height: 16px; }
    .count { min-width: 20px; height: 20px; padding: 0 6px; border-radius: 999px; background: #ffcc00; color: #111; font: 700 12px/20px inherit; text-align: center; }
    .panel { position: absolute; top: 48px; right: 0; width: min(380px, calc(100vw - 28px)); max-height: min(70vh, 560px); display: none; flex-direction: column;
      background: #fff; color: #111; border-radius: 14px; box-shadow: 0 18px 50px rgba(0,0,0,.35); overflow: hidden; }
    .panel.open { display: flex; }
    header { padding: 14px 16px 10px; border-bottom: 1px solid #eee; }
    header b { display: block; font: 700 15px/1.3 inherit; }
    header span { font: 500 12px/1.4 ui-monospace, Menlo, monospace; color: #666; word-break: break-all; }
    textarea { margin: 12px 16px 0; width: calc(100% - 32px); min-height: 96px; resize: vertical; padding: 10px 12px; border: 1px solid #ccc; border-radius: 8px;
      font: 14px/1.45 inherit; color: #111; background: #fafafa; }
    .row { display: flex; align-items: center; justify-content: space-between; gap: 8px; padding: 10px 16px 12px; }
    .hint { font: 12px/1.3 inherit; color: #666; }
    .save { height: 36px; padding: 0 16px; border: 0; border-radius: 999px; background: #111; color: #fff; font: 600 14px inherit; cursor: pointer; }
    .save:disabled { opacity: .4; cursor: default; }
    .msg { padding: 0 16px 8px; font: 13px/1.4 inherit; color: #b00020; }
    .msg.ok { color: #0a7a3d; }
    ul { list-style: none; margin: 0; padding: 4px 16px 14px; overflow: auto; border-top: 1px solid #eee; }
    li { padding: 10px 0; border-bottom: 1px solid #f0f0f0; display: grid; grid-template-columns: 1fr auto; gap: 4px 8px; }
    li p { margin: 0; font: 14px/1.45 inherit; white-space: pre-wrap; word-break: break-word; }
    li time { grid-column: 1; font: 11px/1.3 ui-monospace, Menlo, monospace; color: #888; }
    li button { grid-row: 1 / span 2; grid-column: 2; align-self: start; width: 28px; height: 28px; border: 0; border-radius: 50%; background: transparent; color: #888; cursor: pointer; font-size: 16px; }
    li button:hover { background: #fde7ea; color: #b00020; }
    .empty { padding: 12px 0; font: 13px/1.4 inherit; color: #888; }
  </style>
  <button class="btn" type="button" aria-expanded="false" aria-controls="lab-panel">
    <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3 2.5h7.5L13 5v8.5H3z M10.5 2.5V5H13 M5.5 8h5 M5.5 10.5h3.5" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"/></svg>
    Not ekle <span class="count" hidden>0</span>
  </button>
  <section class="panel" id="lab-panel" role="dialog" aria-label="Bu sayfa için not">
    <header><b>Bu tasarım için not</b><span>${page}</span></header>
    <textarea placeholder="Görüş, revize isteği, beğendiğin ya da beğenmediğin bir şey…" aria-label="Not"></textarea>
    <div class="row"><span class="hint">⌘/Ctrl + Enter ile kaydet</span><button class="save" type="button" disabled>Kaydet</button></div>
    <p class="msg" role="status" hidden></p>
    <ul aria-label="Bu sayfanın notları"></ul>
  </section>`

  const $ = (s) => root.querySelector(s)
  const btn = $('.btn'), panel = $('.panel'), ta = $('textarea'), save = $('.save'), list = $('ul'), msg = $('.msg'), count = $('.count')

  const say = (text, ok) => { msg.hidden = !text; msg.textContent = text || ''; msg.className = 'msg' + (ok ? ' ok' : '') }
  const fmt = (iso) => { try { return new Date(iso).toLocaleString('tr-TR', { dateStyle: 'short', timeStyle: 'short' }) } catch { return iso } }

  async function refresh() {
    try {
      const r = await fetch('/api/notes?page=' + encodeURIComponent(page), { cache: 'no-store' })
      if (!r.ok) throw new Error(r.status)
      const notes = await r.json()
      count.hidden = notes.length === 0
      count.textContent = notes.length
      list.innerHTML = notes.length ? '' : '<li class="empty">Henüz not yok.</li>'
      for (const n of notes.slice().reverse()) {
        const li = document.createElement('li')
        const p = document.createElement('p'); p.textContent = n.note
        const t = document.createElement('time'); t.textContent = '#' + n.id + ' · ' + fmt(n.at)
        const d = document.createElement('button'); d.type = 'button'; d.textContent = '×'; d.setAttribute('aria-label', 'Notu sil #' + n.id)
        d.onclick = async () => { await fetch('/api/notes?id=' + n.id, { method: 'DELETE' }); refresh() }
        li.append(p, d, t); list.append(li)
      }
    } catch {
      say('Not sunucusu kapalı. design-lab klasöründe "python3 serve.py" çalıştırıp sayfayı http://localhost:4747 üzerinden aç.')
    }
  }

  async function submit() {
    const note = ta.value.trim()
    if (!note) return
    save.disabled = true
    try {
      const r = await fetch('/api/notes', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ page, title, note }) })
      if (!r.ok) throw new Error(r.status)
      ta.value = ''
      say('Kaydedildi. feedback.json güncellendi.', true)
      refresh()
    } catch {
      say('Kaydedilemedi: not sunucusu kapalı.')
      save.disabled = false
    }
  }

  const toggle = (open) => {
    panel.classList.toggle('open', open)
    btn.setAttribute('aria-expanded', String(open))
    if (open) { refresh(); setTimeout(() => ta.focus(), 0) }
  }
  btn.onclick = () => toggle(!panel.classList.contains('open'))
  ta.oninput = () => { save.disabled = !ta.value.trim(); say('') }
  ta.onkeydown = (e) => { if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') submit() }
  save.onclick = submit
  root.addEventListener('keydown', (e) => { if (e.key === 'Escape') { toggle(false); btn.focus() } })

  const mount = () => { document.body.append(host); refresh() }
  document.body ? mount() : addEventListener('DOMContentLoaded', mount)
})()
