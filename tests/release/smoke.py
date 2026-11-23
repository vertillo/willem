"""Exercise local and reverse-proxy modes with isolated audio and SQLite."""
import base64
import hashlib
import json
import shutil
import sqlite3
import tempfile
import threading
import os
from pathlib import Path
import subprocess
import time
from urllib.request import Request, urlopen
from urllib.error import HTTPError, URLError

port = os.environ["WILLEM_HOST_PORT"]
origin = os.environ["WILLEM_ORIGIN"] or "http://localhost:" + port
base = "http://127.0.0.1:" + port if origin.startswith("https://") else origin
cookie = ""
csrf = ""


def request(path, method="GET", data=None, expected=200, request_origin=origin, request_base=base, content_type=None):
    body = data if isinstance(data, bytes) else json.dumps(data).encode() if data is not None else None
    headers = {"Origin": request_origin, "Cookie": cookie, "X-CSRF-Token": csrf}
    if body is not None:
        headers["Content-Type"] = content_type or ("image/png" if isinstance(data, bytes) else "application/json")
    try:
        with urlopen(Request(request_base + path, body, headers, method=method), timeout=10) as response:
            assert response.status == expected, response.status
            return response.headers, response.read()
    except HTTPError as error:
        if error.code == expected:
            return error.headers, error.read()
        raise RuntimeError(f"{method} {path} returned {error.code}: {error.read().decode()}") from error


def call(path, method="GET", data=None):
    return json.loads(request(path, method, data)[1])


def login():
    global cookie, csrf
    password = {"password": "willem smoke test password"}
    request("/api/session", "POST", password, expected=403, request_origin="https://wrong.example")
    if origin.startswith("http://"):
        ipv4 = "http://127.0.0.1:" + port
        request("/api/session", "POST", password, expected=403, request_origin=ipv4)
        request("/api/session", "POST", password, request_origin=ipv4, request_base=ipv4)
    headers, body = request("/api/session", "POST", password)
    assert "HttpOnly" in headers["Set-Cookie"]
    assert ("Secure" in headers["Set-Cookie"]) == origin.startswith("https://")
    cookie = headers["Set-Cookie"].split(";", 1)[0]
    csrf = json.loads(body)["csrfToken"]


def wait_for(check):
    for _ in range(100):
        value = check()
        if value:
            return value
        time.sleep(0.1)
    raise RuntimeError("release smoke timed out")


compose = ["docker", "compose", "-p", os.environ["WILLEM_TEST_PROJECT"]]
measuring = os.environ.get("WILLEM_TEST_MEASURE") == "1"
measurements = {}
phase = "scan"
stop = threading.Event()


def sample():
    command = compose + ["exec", "-T", "willem", "sh", "-ec", (
        "cat /sys/fs/cgroup/memory.current /sys/fs/cgroup/memory.peak; "
        "cat /sys/fs/cgroup/cpu.stat /sys/fs/cgroup/io.stat"
    )]
    while not stop.is_set():
        category = phase
        started = time.monotonic()
        page = None if category == "idle" else call("/api/tracks?view=library&limit=50")
        elapsed = round((time.monotonic() - started) * 1000, 2)
        stat = subprocess.check_output(command, text=True).splitlines()
        measurements.setdefault(category, []).append({
            "entries": page["total"] if page else 100000, "list_ms": elapsed if page else None,
            "memory_bytes": int(stat[0]), "memory_peak_bytes": int(stat[1]),
            "cpu_us": int(stat[2].split()[1]),
            "io": [entry for entry in stat[2:] if ":" in entry],
        })
        stop.wait(0.5)


assert call("/healthz") == {"status": "ok"}
assert not list(Path(os.environ["INBOX_DIR"]).glob(".willem-upload-*"))
assert b"on-air-acid-mint" in request("/")[1]
request("/api/tracks?view=inbox", expected=401)
login()
if measuring:
    monitor = threading.Thread(target=sample, daemon=True)
    monitor.start()
    for attempt in range(1800):
        if call("/api/tracks?view=library&limit=1")["total"] == 100000:
            break
        time.sleep(1)
    else:
        raise RuntimeError("100,000-track scan exceeded 30 minutes")
    phase = "idle"
    time.sleep(12)
    phase = "fingerprint"
    subprocess.run(compose + ["exec", "-T", "willem", "sh", "-ec",
                    "for i in $(seq 1 30); do fpcalc -length 8 -json /state/fingerprint.wav; done"],
                   check=True, stdout=subprocess.DEVNULL)
    time.sleep(2)
    phase = "write"
fixture = Path("internal/audio/testdata/original.flac").read_bytes()
upload_path = "/api/uploads?name=original.flac"
upload = json.loads(request(upload_path, "POST", fixture, content_type="application/octet-stream")[1])
assert upload == {"name": "original.flac", "status": "indexed"}, upload
request(upload_path, "POST", fixture, expected=409, content_type="application/octet-stream")
track = wait_for(lambda: next(iter(call("/api/tracks?view=inbox")["items"]), None))
saved = call("/api/views", "POST", {"name": "Release test", "query": {"view": "inbox"}})
scope = call("/api/scopes", "POST", {"query": {"view": "inbox"}, "ids": [track["id"]]})
draft = call("/api/drafts/" + track["id"])
image = base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAIAAACQd1PeAAAADElEQVR4nGNwOKAAAAJkASHQoh/+AAAAAElFTkSuQmCC")
cover_id = json.loads(request("/api/covers", "POST", image)[1])["coverId"]
call("/api/drafts/" + track["id"], "PATCH", {
    "trackRevision": track["revision"], "version": draft["version"], "set": {"title": ["Smoke changed"]}, "coverId": cover_id,
})
preview = call("/api/previews", "POST", {"scopeId": scope["id"], "operation": "move"})
assert preview["needsApproval"] == 1 and preview["ready"] == 0
call("/api/previews/" + preview["id"] + "/approve", "POST", {"trackId": track["id"]})
current = call("/api/previews/" + preview["id"])
assert current["ready"] == 1
assert not call("/api/previews/" + preview["id"] + "/next-approval?after=" + track["id"])["trackId"]
assert (Path(os.environ["INBOX_DIR"]) / "original.flac").read_bytes() == fixture
job = call("/api/previews/" + preview["id"] + "/confirm", "POST", {"version": current["version"]})


def completed():
    current_job = call("/api/jobs/" + job["id"])
    assert current_job["status"] not in ("failed", "paused", "partial"), current_job
    return current_job["status"] == "complete"


wait_for(completed)
assert not (Path(os.environ["INBOX_DIR"]) / "original.flac").exists()
assert len(list(Path(os.environ["MUSIC_LIBRARY_DIR"]).glob("*.flac"))) == (100001 if measuring else 1)
written = call("/api/tracks/" + track["id"])
assert written["revision"] > track["revision"]
artwork = "/api/tracks/" + track["id"] + "/artwork?revision="
assert request(artwork + str(written["revision"]))[1] == image
request(artwork + str(track["revision"]), expected=404)
if measuring:
    time.sleep(1)
    stop.set()
    monitor.join(5)
    assert not monitor.is_alive()
    for category in ("scan", "idle", "fingerprint", "write"):
        rows = measurements[category]
        print(category, json.dumps({
            "samples": len(rows), "entries": rows[-1]["entries"],
            "max_memory_mib": round(max(row["memory_bytes"] for row in rows) / 2**20, 1),
            "peak_since_start_mib": round(max(row["memory_peak_bytes"] for row in rows) / 2**20, 1),
            "max_list_ms": max((row["list_ms"] for row in rows if row["list_ms"] is not None), default=None),
            "cpu_delta_ms": round((rows[-1]["cpu_us"] - rows[0]["cpu_us"]) / 1000, 1),
            "io_first": rows[0]["io"], "io_last": rows[-1]["io"],
        }), flush=True)
    assert max(row["memory_bytes"] for row in measurements["idle"]) <= 256 * 2**20
    assert max(row["memory_peak_bytes"] for rows in measurements.values() for row in rows) <= 512 * 2**20
    raise SystemExit
if os.environ.get("WILLEM_TEST_RESTORE") == "1":
    with tempfile.TemporaryDirectory(dir=Path(os.environ["WILLEM_DATA_DIR"]).parent) as backup:
        folders = ("WILLEM_DATA_DIR", "INBOX_DIR", "MUSIC_LIBRARY_DIR")
        subprocess.run(compose + ["stop"], check=True)
        for name in folders:
            shutil.copytree(os.environ[name], Path(backup) / name)
        with sqlite3.connect(Path(backup) / "WILLEM_DATA_DIR" / "willem.db") as db:
            assert db.execute("PRAGMA integrity_check").fetchone() == ("ok",)
            assert db.execute("PRAGMA foreign_key_check").fetchall() == []
            print("Backed up SQLite schema", db.execute("PRAGMA user_version").fetchone()[0])
        restored = {}
        for name in folders:
            destination = Path(os.environ[name]).with_name(name.lower() + "-restored")
            shutil.copytree(Path(backup) / name, destination)
            restored[name] = str(destination)
        subprocess.run(compose + ["up", "-d", "--no-build", "--wait"], env={**os.environ, **restored}, check=True)
        os.environ.update(restored)
else:
    subprocess.run(compose + ["restart"], check=True)
    def healthy():
        try:
            return call("/healthz") == {"status": "ok"}
        except (OSError, URLError):
            return False
    wait_for(healthy)
login()
assert any(view["id"] == saved["id"] for view in call("/api/views"))
assert call("/api/tracks?view=library")["items"][0]["tags"]["title"] == ["Smoke changed"]
assert request("/api/covers/" + cover_id)[1] == image
assert call("/api/history")["batches"][0]["undoAvailable"]
settings = call("/api/settings")
assert "downloadedCoverMaxBytes" not in settings
call("/api/settings", "PUT", {**settings, "pattern": "{title}", "downloadedCoverMaxBytes": 1024})
assert call("/api/settings/reset", "POST") == settings
assert call("/api/history")["batches"][0]["undoAvailable"]
call("/api/history/" + job["id"] + "/undo", "POST")
wait_for(lambda: call("/api/history")["batches"][0]["undoStatus"] == "undone")
assert (Path(os.environ["INBOX_DIR"]) / "original.flac").read_bytes() == Path("internal/audio/testdata/original.flac").read_bytes()
assert not list(Path(os.environ["MUSIC_LIBRARY_DIR"]).glob("*.flac"))
assert call("/api/drafts/" + track["id"])["coverId"] == cover_id
# Move again so a complete reset wipes an available Undo while leaving the move on disk.
scope = call("/api/scopes", "POST", {"query": {"view": "inbox"}, "ids": [track["id"]]})
preview = call("/api/previews", "POST", {"scopeId": scope["id"], "operation": "move"})
call("/api/previews/" + preview["id"] + "/approve", "POST", {"trackId": track["id"]})
current = call("/api/previews/" + preview["id"])
job = call("/api/previews/" + preview["id"] + "/confirm", "POST", {"version": current["version"]})
wait_for(completed)
assert call("/api/history")["batches"][0]["undoAvailable"]
current_track = call("/api/tracks/" + track["id"])
current_draft = call("/api/drafts/" + track["id"])
call("/api/drafts/" + track["id"], "PATCH", {
    "trackRevision": current_track["revision"], "version": current_draft["version"], "set": {"title": ["Unwritten draft"]},
})
call("/api/settings", "PUT", {**settings, "pattern": "{title}"})
def audio_digest():
    return {
        (name, str(file.relative_to(os.environ[name]))): hashlib.sha256(file.read_bytes()).hexdigest()
        for name in ("INBOX_DIR", "MUSIC_LIBRARY_DIR")
        for file in Path(os.environ[name]).rglob("*.flac")
    }

audio_before = audio_digest()
state_dir = Path(os.environ["WILLEM_DATA_DIR"])
sentinel = state_dir / "unmanaged.txt"
sentinel.write_text("keep")
initiator = (cookie, csrf)
cookie = csrf = ""
login()
other = cookie
cookie, csrf = initiator
request("/api/reset", "POST", {"confirmation": "wrong", "generation": 0}, expected=400)
# Discard the response body as if the initiating tab lost it after the commit.
request("/api/reset", "POST", {"confirmation": "RESET", "generation": 0}, expected=202)
session = call("/api/session")
assert session["resetGeneration"] == 1 and session["csrfToken"] != csrf
csrf = session["csrfToken"]

def reset_scanned():
    current = call("/api/reset")
    if current["phase"] == "complete" and call("/api/jobs/" + current["scanJobId"])["status"] == "complete":
        return current
    return None

reset_state = wait_for(reset_scanned)
assert call("/api/reset", "POST", {"confirmation": "RESET", "generation": 0}) == reset_state
assert call("/api/settings") == settings and not call("/api/views")
assert not call("/api/history")["batches"]
request("/api/drafts/" + track["id"], expected=404)
assert call("/api/tracks?view=library")["items"][0]["tags"]["title"] == ["Smoke changed"]
assert [item["jobId"] for item in call("/api/notifications")["items"]] == [reset_state["scanJobId"]]
assert audio_digest() == audio_before
assert sentinel.read_text() == "keep" and not (state_dir / "covers").exists() and not (state_dir / "undo").exists()
cookie = other
request("/api/session", expected=401)
login()
assert call("/api/session")["resetGeneration"] == 1

# Seed the durable state at the checkpoint between the SQLite commit and cover cleanup.
subprocess.run(compose + ["stop"], check=True)
with sqlite3.connect(state_dir / "willem.db") as db:
    db.execute("UPDATE workspace_reset SET phase='cleaning'")
    db.execute("DELETE FROM notifications")
    db.execute("DELETE FROM tracks")
    db.execute("UPDATE jobs SET status='queued' WHERE id=?", (reset_state["scanJobId"],))
(state_dir / "covers").mkdir()
(state_dir / "covers" / "interrupted").write_text("remove")
subprocess.run(compose + ["up", "-d", "--no-build", "--wait"], check=True)
login()
assert wait_for(reset_scanned) == reset_state
assert not (state_dir / "covers").exists() and audio_digest() == audio_before
assert [item["jobId"] for item in call("/api/notifications")["items"]] == [reset_state["scanJobId"]]
request("/api/session", "DELETE", expected=204)
request("/api/tracks?view=inbox", expected=401)
print("Verified Compose health, upload, move, artwork, preference reset, undo, and full reset recovery.")

if os.environ.get("WILLEM_TEST_RESTORE") == "1":
    print("Verified restored SQLite state, operation journal, snapshot and original audio on separate mounts.")
