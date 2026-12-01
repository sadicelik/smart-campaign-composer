#!/usr/bin/env python3
"""Design lab server: serves this folder and stores every page's notes in feedback.json.

GET  /api/notes            -> all notes
GET  /api/notes?page=X     -> notes for one page
POST /api/notes            -> {page, note} appended with a timestamp
DELETE /api/notes?id=N     -> remove one note
Run: python3 serve.py  (http://localhost:4747)
"""
import json, os, threading, time
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse, parse_qs

ROOT = os.path.dirname(os.path.abspath(__file__))
STORE = os.path.join(ROOT, "feedback.json")
LOCK = threading.Lock()

def load():
    try:
        with open(STORE, encoding="utf-8") as f:
            return json.load(f)
    except (FileNotFoundError, json.JSONDecodeError):
        return {"notes": []}

def save(data):
    tmp = STORE + ".tmp"
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(data, f, ensure_ascii=False, indent=2)
    os.replace(tmp, STORE)  # atomic: a crash never leaves half a file

class Handler(SimpleHTTPRequestHandler):
    def __init__(self, *a, **k):
        super().__init__(*a, directory=ROOT, **k)

    def _json(self, code, body):
        raw = json.dumps(body, ensure_ascii=False).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(raw)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self):
        u = urlparse(self.path)
        if u.path != "/api/notes":
            return super().do_GET()
        page = parse_qs(u.query).get("page", [None])[0]
        notes = load()["notes"]
        self._json(200, [n for n in notes if page is None or n["page"] == page])

    def do_POST(self):
        if urlparse(self.path).path != "/api/notes":
            return self._json(404, {"error": "not_found"})
        try:
            n = int(self.headers.get("Content-Length", 0))
            body = json.loads(self.rfile.read(min(n, 20000)) or b"{}")
            page, note = str(body.get("page", ""))[:120], str(body.get("note", "")).strip()[:4000]
        except (ValueError, json.JSONDecodeError):
            return self._json(400, {"error": "bad_json"})
        if not page or not note:
            return self._json(400, {"error": "page_and_note_required"})
        with LOCK:
            data = load()
            nid = max([x["id"] for x in data["notes"]] or [0]) + 1
            entry = {"id": nid, "page": page, "title": str(body.get("title", ""))[:200], "note": note,
                     "at": time.strftime("%Y-%m-%dT%H:%M:%S%z")}
            data["notes"].append(entry)
            save(data)
        self._json(201, entry)

    def do_DELETE(self):
        u = urlparse(self.path)
        if u.path != "/api/notes":
            return self._json(404, {"error": "not_found"})
        try:
            nid = int(parse_qs(u.query).get("id", ["0"])[0])
        except ValueError:
            return self._json(400, {"error": "bad_id"})
        with LOCK:
            data = load()
            data["notes"] = [x for x in data["notes"] if x["id"] != nid]
            save(data)
        self._json(200, {"deleted": nid})

    def log_message(self, *a):
        pass

if __name__ == "__main__":
    if not os.path.exists(STORE):
        save({"notes": []})
    print("design lab on http://localhost:4747")
    ThreadingHTTPServer(("127.0.0.1", 4747), Handler).serve_forever()
