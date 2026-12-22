#!/usr/bin/env python3
"""
Build vps.mthan.net locally and publish release artifacts to Google Drive.
Each build creates a build-time folder (YYYYMMDD-HHMMSS) inside GDRIVE_FOLDER_ID
and updates latest.json at the root of GDRIVE_FOLDER_ID.

Uses only Python 3 standard library (no pip packages required).

Usage:
  ./scripts/deploy.py                 # Build + upload to Google Drive
  ./scripts/deploy.py --test          # Verify Google Drive connection & target folder
  ./scripts/deploy.py --no-build      # Upload existing public/dist + public/install.sh
  ./scripts/deploy.py --folder-id ID  # Override target Google Drive folder ID
"""

import argparse
import datetime
import hashlib
import http.server
import json
import os
import socketserver
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import webbrowser
from pathlib import Path

ROOT_DIR = Path(__file__).resolve().parent.parent
WORKSPACE_DIR = ROOT_DIR.parent
DEFAULT_ENV_FILE = ROOT_DIR / ".env.gdrive"
DEFAULT_TOKEN_PATH = Path.home() / ".config" / "mthan-vps" / "gdrive-token.json"
SCOPES = "https://www.googleapis.com/auth/drive"
DRIVE_API = "https://www.googleapis.com/drive/v3"
UPLOAD_API = "https://www.googleapis.com/upload/drive/v3"
CHUNK_SIZE = 4 * 1024 * 1024  # 4 MiB chunks for resumable upload


def load_env_file(path: Path) -> dict[str, str]:
    values: dict[str, str] = {}
    if path.is_file():
        for raw_line in path.read_text(encoding="utf-8").splitlines():
            line = raw_line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            k, v = line.split("=", 1)
            k = k.strip()
            v = v.strip()
            if len(v) >= 2 and ((v[0] == v[-1] == '"') or (v[0] == v[-1] == "'")):
                v = v[1:-1]
            values[k] = v

    # Fallback: read "secrets" block from gdrive.json / grdive.json if present
    cred_path = find_credentials_file(None)
    if cred_path:
        try:
            raw = json.loads(cred_path.read_text(encoding="utf-8"))
            secrets = raw.get("secrets")
            if isinstance(secrets, dict):
                for k, v in secrets.items():
                    if k not in values and isinstance(v, str) and v.strip():
                        values[k] = v.strip()
        except Exception:
            pass
    return values


def find_credentials_file(explicit: str | None) -> Path | None:
    candidates = []
    if explicit:
        candidates.append(Path(explicit).expanduser())
    env_path = os.environ.get("GDRIVE_CREDENTIALS")
    if env_path:
        candidates.append(Path(env_path).expanduser())
    candidates.extend([
        ROOT_DIR / "gdrive.json",
        ROOT_DIR / "grdive.json",
        WORKSPACE_DIR / "gdrive.json",
        WORKSPACE_DIR / "grdive.json",
    ])
    for p in candidates:
        if p.is_file():
            return p
    return None


def load_oauth_client(explicit_cred: str | None, env_vals: dict[str, str]) -> dict:
    client_id = (os.environ.get("GDRIVE_CLIENT_ID") or env_vals.get("GDRIVE_CLIENT_ID") or "").strip()
    client_secret = (os.environ.get("GDRIVE_CLIENT_SECRET") or env_vals.get("GDRIVE_CLIENT_SECRET") or "").strip()
    if client_id and client_secret:
        return {
            "client_id": client_id,
            "client_secret": client_secret,
            "auth_uri": "https://accounts.google.com/o/oauth2/v2/auth",
            "token_uri": "https://oauth2.googleapis.com/token",
        }

    cred_path = find_credentials_file(explicit_cred)
    if not cred_path:
        raise SystemExit(
            "ERROR: Missing Google Drive credentials.\n"
            "Configure vps.mthan.net/.env.gdrive or provide gdrive.json / grdive.json."
        )
    data = json.loads(cred_path.read_text(encoding="utf-8"))
    if "installed" in data:
        return data["installed"]
    if "web" in data:
        return data["web"]
    raise SystemExit(f"ERROR: Unsupported credentials format in {cred_path}.")


def http_json(url: str, method: str = "GET", headers: dict | None = None, body: bytes | None = None) -> dict:
    req = urllib.request.Request(url, data=body, headers=headers or {}, method=method)
    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            raw = resp.read()
            return json.loads(raw.decode("utf-8")) if raw else {}
    except urllib.error.HTTPError as e:
        err_body = e.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"HTTP {e.code} {method} {url}: {err_body}") from e


def exchange_code_for_token(client: dict, code: str, redirect_uri: str) -> dict:
    payload = urllib.parse.urlencode({
        "code": code,
        "client_id": client["client_id"],
        "client_secret": client["client_secret"],
        "redirect_uri": redirect_uri,
        "grant_type": "authorization_code",
    }).encode("utf-8")
    tok = http_json(
        client["token_uri"],
        method="POST",
        headers={"Content-Type": "application/x-www-form-urlencoded"},
        body=payload,
    )
    tok["expires_at"] = time.time() + int(tok.get("expires_in", 3600)) - 60
    return tok


def refresh_access_token(client: dict, refresh_token: str) -> dict:
    payload = urllib.parse.urlencode({
        "refresh_token": refresh_token,
        "client_id": client["client_id"],
        "client_secret": client["client_secret"],
        "grant_type": "refresh_token",
    }).encode("utf-8")
    tok = http_json(
        client["token_uri"],
        method="POST",
        headers={"Content-Type": "application/x-www-form-urlencoded"},
        body=payload,
    )
    tok["refresh_token"] = refresh_token
    tok["expires_at"] = time.time() + int(tok.get("expires_in", 3600)) - 60
    return tok


def run_browser_oauth(client: dict) -> dict:
    auth_result: dict[str, str | None] = {"code": None, "error": None}

    class CallbackHandler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            parsed = urllib.parse.urlparse(self.path)
            qs = urllib.parse.parse_qs(parsed.query)
            if "code" in qs:
                auth_result["code"] = qs["code"][0]
                body = b"<h2>Google Drive authorized! You can close this tab and return to the terminal.</h2>"
            else:
                auth_result["error"] = qs.get("error", ["unknown_error"])[0]
                body = f"<h2>Authorization failed: {auth_result['error']}</h2>".encode("utf-8")
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, format, *args):
            pass

    with socketserver.TCPServer(("127.0.0.1", 0), CallbackHandler) as httpd:
        port = httpd.server_address[1]
        redirect_uri = f"http://localhost:{port}"
        auth_url = client["auth_uri"] + "?" + urllib.parse.urlencode({
            "client_id": client["client_id"],
            "redirect_uri": redirect_uri,
            "response_type": "code",
            "scope": SCOPES,
            "access_type": "offline",
            "prompt": "consent",
        })

        print("\nOpening browser for one-time Google Drive authorization...")
        print(f"If the browser does not open automatically, visit:\n\n  {auth_url}\n")
        try:
            webbrowser.open(auth_url)
        except Exception:
            pass

        httpd.timeout = 300
        httpd.handle_request()

    if auth_result["error"]:
        raise SystemExit(f"ERROR: Google OAuth failed: {auth_result['error']}")
    if not auth_result["code"]:
        raise SystemExit("ERROR: Timed out waiting for Google OAuth callback.")

    return exchange_code_for_token(client, auth_result["code"], redirect_uri)


def get_access_token(client: dict, env_vals: dict[str, str], token_path: Path, force_reauth: bool = False) -> str:
    env_refresh = (os.environ.get("GDRIVE_REFRESH_TOKEN") or env_vals.get("GDRIVE_REFRESH_TOKEN") or "").strip()
    if not force_reauth and env_refresh:
        tok = refresh_access_token(client, env_refresh)
        return tok["access_token"]

    token_data = None
    if not force_reauth and token_path.is_file():
        try:
            token_data = json.loads(token_path.read_text(encoding="utf-8"))
        except Exception:
            token_data = None

    if token_data and token_data.get("access_token") and time.time() < float(token_data.get("expires_at", 0)):
        return token_data["access_token"]

    if token_data and token_data.get("refresh_token"):
        try:
            token_data = refresh_access_token(client, token_data["refresh_token"])
        except Exception as e:
            print(f"Saved refresh token failed ({e}); re-authenticating...", file=sys.stderr)
            token_data = run_browser_oauth(client)
    else:
        token_data = run_browser_oauth(client)

    token_path.parent.mkdir(parents=True, exist_ok=True)
    token_path.write_text(json.dumps(token_data, indent=2), encoding="utf-8")
    os.chmod(token_path, 0o600)
    return token_data["access_token"]


def drive_headers(access_token: str, extra: dict | None = None) -> dict:
    h = {"Authorization": f"Bearer {access_token}"}
    if extra:
        h.update(extra)
    return h


def find_item(access_token: str, name: str, parent_id: str | None = None, mime_type: str | None = None) -> dict | None:
    safe_name = name.replace("\\", "\\\\").replace("'", "\\'")
    clauses = [f"name = '{safe_name}'", "trashed = false"]
    if parent_id:
        clauses.append(f"'{parent_id}' in parents")
    if mime_type:
        clauses.append(f"mimeType = '{mime_type}'")
    q = " and ".join(clauses)
    url = f"{DRIVE_API}/files?" + urllib.parse.urlencode({
        "q": q,
        "fields": "files(id,name,mimeType,modifiedTime,size)",
        "supportsAllDrives": "true",
        "includeItemsFromAllDrives": "true",
        "pageSize": "10",
    })
    res = http_json(url, headers=drive_headers(access_token))
    files = res.get("files", [])
    return files[0] if files else None


def ensure_folder(access_token: str, name: str, parent_id: str = "root") -> str:
    folder_mime = "application/vnd.google-apps.folder"
    existing = find_item(access_token, name, parent_id=parent_id, mime_type=folder_mime)
    if existing:
        return existing["id"]

    meta: dict = {"name": name, "mimeType": folder_mime, "parents": [parent_id]}
    url = f"{DRIVE_API}/files?supportsAllDrives=true&fields=id,name"
    created = http_json(
        url,
        method="POST",
        headers=drive_headers(access_token, {"Content-Type": "application/json; charset=utf-8"}),
        body=json.dumps(meta).encode("utf-8"),
    )
    return created["id"]


def guess_content_type(filename: str) -> str:
    lower = filename.lower()
    if lower.endswith(".json"):
        return "application/json"
    if lower.endswith(".sh"):
        return "text/x-shellscript"
    if lower.endswith(".sha256") or lower.endswith(".txt"):
        return "text/plain"
    return "application/octet-stream"


def upload_file_resumable(access_token: str, local_path: Path, parent_id: str, remote_name: str | None = None) -> dict:
    name = remote_name or local_path.name
    file_size = local_path.stat().st_size
    content_type = guess_content_type(name)
    existing = find_item(access_token, name, parent_id=parent_id)

    if existing:
        init_url = f"{UPLOAD_API}/files/{existing['id']}?uploadType=resumable&supportsAllDrives=true&fields=id,name,size,modifiedTime"
        method = "PATCH"
        meta = {"name": name, "mimeType": content_type}
        action = "Updating"
    else:
        init_url = f"{UPLOAD_API}/files?uploadType=resumable&supportsAllDrives=true&fields=id,name,size,modifiedTime"
        method = "POST"
        meta = {"name": name, "mimeType": content_type, "parents": [parent_id]}
        action = "Creating"

    init_req = urllib.request.Request(
        init_url,
        data=json.dumps(meta).encode("utf-8"),
        headers=drive_headers(access_token, {
            "Content-Type": "application/json; charset=UTF-8",
            "X-Upload-Content-Type": content_type,
            "X-Upload-Content-Length": str(file_size),
        }),
        method=method,
    )
    with urllib.request.urlopen(init_req, timeout=60) as resp:
        upload_url = resp.headers.get("Location")
        if not upload_url:
            raise RuntimeError(f"Missing resumable upload Location header for {name}")

    print(f"  {action} {name} ({file_size / (1024 * 1024):.2f} MiB)...", flush=True)

    with local_path.open("rb") as f:
        offset = 0
        while True:
            chunk = f.read(CHUNK_SIZE)
            if not chunk:
                break
            end = offset + len(chunk) - 1
            req = urllib.request.Request(
                upload_url,
                data=chunk,
                headers={
                    "Content-Type": content_type,
                    "Content-Length": str(len(chunk)),
                    "Content-Range": f"bytes {offset}-{end}/{file_size}",
                },
                method="PUT",
            )
            try:
                with urllib.request.urlopen(req, timeout=180) as resp:
                    raw = resp.read()
                    return json.loads(raw.decode("utf-8"))
            except urllib.error.HTTPError as e:
                if e.code == 308:
                    offset = end + 1
                    continue
                err_body = e.read().decode("utf-8", errors="replace")
                raise RuntimeError(f"Upload failed for {name} (HTTP {e.code}): {err_body}") from e

    raise RuntimeError(f"Upload ended unexpectedly for {name}")


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def write_checksums(dist_dir: Path, install_sh: Path) -> tuple[Path, dict[str, str]]:
    checksums_path = dist_dir / "checksums.sha256"
    hashes: dict[str, str] = {}
    lines = []
    for name, fpath in [
        ("mthan-vps", dist_dir / "mthan-vps"),
        ("mthanctl", dist_dir / "mthanctl"),
        ("version.json", dist_dir / "version.json"),
        ("install.sh", install_sh),
    ]:
        if not fpath.is_file():
            raise SystemExit(f"ERROR: Missing build artifact: {fpath}")
        digest = sha256_file(fpath)
        hashes[name] = digest
        lines.append(f"{digest}  {name}")
    checksums_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return checksums_path, hashes


def format_build_folder_name(version_info: dict) -> str:
    ver = str(version_info.get("version") or "").strip()
    if len(ver) == 14 and ver.isdigit():
        return f"{ver[:8]}-{ver[8:]}"
    return datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%d-%H%M%S")


def run_local_build() -> None:
    build_script = ROOT_DIR / "scripts" / "build.sh"
    print("Building vps.mthan.net locally (linux/amd64)...")
    env = os.environ.copy()
    env.setdefault("GOOS", "linux")
    env.setdefault("GOARCH", "amd64")
    env.setdefault("CGO_ENABLED", "1")
    subprocess.run([str(build_script)], cwd=str(ROOT_DIR), env=env, check=True)


def main() -> None:
    env_vals = load_env_file(DEFAULT_ENV_FILE)

    parser = argparse.ArgumentParser(description="Build vps.mthan.net locally and upload to Google Drive.")
    parser.add_argument("--credentials", help="Path to Google OAuth client JSON")
    parser.add_argument("--token", default=str(DEFAULT_TOKEN_PATH), help=f"Fallback OAuth token path (default: {DEFAULT_TOKEN_PATH})")
    parser.add_argument(
        "--folder-id",
        default=os.environ.get("GDRIVE_FOLDER_ID") or env_vals.get("GDRIVE_FOLDER_ID"),
        help="Target Google Drive root folder ID",
    )
    parser.add_argument("--test", action="store_true", help="Verify Google Drive connection and target folder")
    parser.add_argument("--no-build", action="store_true", help="Skip local build and upload existing artifacts")
    parser.add_argument("--reauth", action="store_true", help="Force new browser OAuth login")
    args = parser.parse_args()

    if not args.folder_id:
        raise SystemExit("ERROR: Missing GDRIVE_FOLDER_ID (set in .env.gdrive or pass --folder-id).")

    client = load_oauth_client(args.credentials, env_vals)
    token_path = Path(args.token).expanduser()

    access_token = get_access_token(client, env_vals, token_path, force_reauth=args.reauth)

    about = http_json(
        f"{DRIVE_API}/about?fields=user(displayName,emailAddress)",
        headers=drive_headers(access_token),
    )
    user = about.get("user", {})
    print(f"Connected to Google Drive as: {user.get('displayName')} <{user.get('emailAddress')}>")

    folder_meta = http_json(
        f"{DRIVE_API}/files/{urllib.parse.quote(args.folder_id)}?fields=id,name,mimeType&supportsAllDrives=true",
        headers=drive_headers(access_token),
    )
    print(f"Target Drive folder: {folder_meta.get('name')} ({folder_meta.get('id')})")

    if args.test:
        return

    if not args.no_build:
        run_local_build()

    dist_dir = ROOT_DIR / "public" / "dist"
    install_sh = ROOT_DIR / "public" / "install.sh"
    version_path = dist_dir / "version.json"
    version_info = json.loads(version_path.read_text(encoding="utf-8")) if version_path.is_file() else {}

    checksums_path, hashes = write_checksums(dist_dir, install_sh)
    build_id = format_build_folder_name(version_info)
    build_folder_id = ensure_folder(access_token, build_id, parent_id=args.folder_id)

    print(f"\nUploading build {build_id} into Drive folder {build_folder_id}...")
    upload_targets = [
        ("install.sh", install_sh),
        ("mthan-vps", dist_dir / "mthan-vps"),
        ("mthanctl", dist_dir / "mthanctl"),
        ("version.json", version_path),
        ("checksums.sha256", checksums_path),
    ]

    uploaded_files = {}
    for name, fpath in upload_targets:
        res = upload_file_resumable(access_token, fpath, build_folder_id, remote_name=name)
        uploaded_files[name] = {
            "name": name,
            "driveFileId": res["id"],
            "size": fpath.stat().st_size,
            "sha256": hashes.get(name, sha256_file(fpath)),
        }

    latest_manifest = {
        "service": "vps.mthan.net",
        "version": version_info.get("version", build_id.replace("-", "")),
        "buildId": build_id,
        "buildTime": version_info.get("buildTime", datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")),
        "folderId": build_folder_id,
        "files": uploaded_files,
    }
    latest_path = dist_dir / "latest.json"
    latest_path.write_text(json.dumps(latest_manifest, indent=2) + "\n", encoding="utf-8")
    latest_uploaded = upload_file_resumable(access_token, latest_path, args.folder_id, remote_name="latest.json")

    print(f"\nPublished build {build_id} successfully!")
    print(f"  Build folder : https://drive.google.com/drive/folders/{build_folder_id}")
    print(f"  latest.json  : id={latest_uploaded['id']}")
    for name, info in uploaded_files.items():
        print(f"  - {name:18s} id={info['driveFileId']}")


if __name__ == "__main__":
    main()
