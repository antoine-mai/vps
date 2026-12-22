export interface Env {
  ASSETS: Fetcher;
  GDRIVE_CLIENT_ID: string;
  GDRIVE_CLIENT_SECRET: string;
  GDRIVE_REFRESH_TOKEN: string;
  GDRIVE_FOLDER_ID: string;
}

interface ManifestFile {
  name: string;
  driveFileId: string;
  size: number;
  sha256: string;
}

interface LatestManifest {
  service?: string;
  version: string;
  buildId: string;
  buildTime: string;
  folderId: string;
  files: Record<string, ManifestFile>;
}

interface DriveFileMeta {
  id: string;
  name: string;
  size?: string;
  mimeType?: string;
  modifiedTime?: string;
}

let cachedToken: { accessToken: string; expiresAt: number } | null = null;
let cachedManifest: { data: LatestManifest; expiresAt: number } | null = null;

const ALLOWED_DIST_FILES = new Set([
  'mthan-vps',
  'mthanctl',
  'version.json',
  'checksums.sha256',
  'install.sh',
]);

function escapeDriveQuery(str: string): string {
  return str.replace(/\\/g, '\\\\').replace(/'/g, "\\'");
}

function guessContentType(filename: string): string {
  const lower = filename.toLowerCase();
  if (lower.endsWith('.json')) return 'application/json; charset=utf-8';
  if (lower.endsWith('.sh')) return 'text/x-shellscript; charset=utf-8';
  if (lower.endsWith('.sha256') || lower.endsWith('.txt')) return 'text/plain; charset=utf-8';
  return 'application/octet-stream';
}

function hasDriveConfig(env: Env): boolean {
  return Boolean(
    env.GDRIVE_CLIENT_ID &&
      env.GDRIVE_CLIENT_SECRET &&
      env.GDRIVE_REFRESH_TOKEN &&
      env.GDRIVE_FOLDER_ID
  );
}

async function getDriveAccessToken(env: Env): Promise<string> {
  const now = Date.now();
  if (cachedToken && cachedToken.expiresAt > now + 120_000) {
    return cachedToken.accessToken;
  }

  const res = await fetch('https://oauth2.googleapis.com/token', {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: new URLSearchParams({
      client_id: env.GDRIVE_CLIENT_ID,
      client_secret: env.GDRIVE_CLIENT_SECRET,
      refresh_token: env.GDRIVE_REFRESH_TOKEN,
      grant_type: 'refresh_token',
    }),
  });

  const data = (await res.json()) as { access_token?: string; expires_in?: number; error?: string };
  if (!res.ok || !data.access_token) {
    throw new Error(`Google OAuth refresh failed (${res.status}): ${data.error || 'unknown error'}`);
  }

  const expiresInSec = typeof data.expires_in === 'number' ? data.expires_in : 3600;
  cachedToken = {
    accessToken: data.access_token,
    expiresAt: now + expiresInSec * 1000,
  };
  return data.access_token;
}

async function driveFindChild(
  accessToken: string,
  parentId: string,
  name: string,
  mimeType?: string
): Promise<DriveFileMeta | null> {
  let q = `'${escapeDriveQuery(parentId)}' in parents and name = '${escapeDriveQuery(name)}' and trashed = false`;
  if (mimeType) {
    q += ` and mimeType = '${escapeDriveQuery(mimeType)}'`;
  }

  const url = new URL('https://www.googleapis.com/drive/v3/files');
  url.searchParams.set('q', q);
  url.searchParams.set('fields', 'files(id,name,size,mimeType,modifiedTime)');
  url.searchParams.set('orderBy', 'modifiedTime desc');
  url.searchParams.set('pageSize', '5');
  url.searchParams.set('supportsAllDrives', 'true');
  url.searchParams.set('includeItemsFromAllDrives', 'true');

  const res = await fetch(url.toString(), {
    headers: { Authorization: `Bearer ${accessToken}` },
  });
  if (!res.ok) {
    throw new Error(`Drive search failed (${res.status})`);
  }

  const data = (await res.json()) as { files?: DriveFileMeta[] };
  return data.files && data.files.length > 0 ? data.files[0] : null;
}

async function fetchLatestManifest(env: Env, bypassCache = false): Promise<LatestManifest | null> {
  const now = Date.now();
  if (!bypassCache && cachedManifest && cachedManifest.expiresAt > now) {
    return cachedManifest.data;
  }

  const accessToken = await getDriveAccessToken(env);
  const latestFile = await driveFindChild(accessToken, env.GDRIVE_FOLDER_ID, 'latest.json');
  if (!latestFile) return null;

  const res = await fetch(
    `https://www.googleapis.com/drive/v3/files/${encodeURIComponent(latestFile.id)}?alt=media&supportsAllDrives=true`,
    { headers: { Authorization: `Bearer ${accessToken}` } }
  );
  if (!res.ok) {
    throw new Error(`Failed to fetch latest.json (${res.status})`);
  }

  const manifest = (await res.json()) as LatestManifest;
  cachedManifest = {
    data: manifest,
    expiresAt: now + 30_000, // 30s isolate cache
  };
  return manifest;
}

async function streamDriveFile(
  env: Env,
  fileId: string,
  filename: string,
  request: Request,
  cacheControl: string
): Promise<Response> {
  const accessToken = await getDriveAccessToken(env);
  const upstreamHeaders = new Headers({
    Authorization: `Bearer ${accessToken}`,
  });

  const range = request.headers.get('Range');
  if (range) {
    upstreamHeaders.set('Range', range);
  }

  const isHead = request.method === 'HEAD';
  const url = `https://www.googleapis.com/drive/v3/files/${encodeURIComponent(fileId)}?alt=media&supportsAllDrives=true`;
  const upstream = await fetch(url, {
    method: 'GET',
    headers: upstreamHeaders,
  });

  if (!upstream.ok && upstream.status !== 206) {
    return new Response(`Upstream Drive error (${upstream.status})`, { status: 502 });
  }

  const headers = new Headers();
  headers.set('Content-Type', guessContentType(filename));
  headers.set('Cache-Control', cacheControl);
  headers.set('Accept-Ranges', 'bytes');

  const contentLength = upstream.headers.get('Content-Length');
  if (contentLength) headers.set('Content-Length', contentLength);
  const contentRange = upstream.headers.get('Content-Range');
  if (contentRange) headers.set('Content-Range', contentRange);

  if (filename === 'mthan-vps' || filename === 'mthanctl') {
    headers.set('Content-Disposition', `attachment; filename="${filename}"`);
  }

  if (isHead) {
    upstream.body?.cancel();
    return new Response(null, { status: upstream.status, headers });
  }

  return new Response(upstream.body, {
    status: upstream.status,
    headers,
  });
}

function jsonResponse(data: unknown, status = 200, cacheControl = 'public, max-age=30'): Response {
  return new Response(JSON.stringify(data, null, 2) + '\n', {
    status,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': cacheControl,
      'Access-Control-Allow-Origin': '*',
    },
  });
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    const pathname = url.pathname;

    if (request.method !== 'GET' && request.method !== 'HEAD') {
      return new Response('Method Not Allowed', { status: 405 });
    }

    // 1. Public release metadata for landing page & tooling
    if (pathname === '/api/latest' || pathname === '/latest.json') {
      if (!hasDriveConfig(env)) {
        return jsonResponse({ error: 'Google Drive storage is not configured' }, 503, 'no-store');
      }
      try {
        const manifest = await fetchLatestManifest(env);
        if (!manifest) {
          return jsonResponse({ error: 'No release published yet' }, 404, 'no-store');
        }
        const origin = url.origin;
        const files = Object.values(manifest.files || {}).map((f) => ({
          name: f.name,
          size: f.size,
          sha256: f.sha256,
          url: f.name === 'install.sh' ? `${origin}/install.sh` : `${origin}/dist/${f.name}`,
        }));
        return jsonResponse({
          service: manifest.service || 'vps.mthan.net',
          version: manifest.version,
          buildId: manifest.buildId,
          buildTime: manifest.buildTime,
          installCommand: `curl -fsSL ${origin}/install.sh | sudo bash`,
          reinstallCommand: `curl -fsSL ${origin}/install.sh | sudo bash -s -- --reinstall`,
          files,
        });
      } catch (err) {
        return jsonResponse(
          { error: err instanceof Error ? err.message : 'Failed to load latest release' },
          502,
          'no-store'
        );
      }
    }

    // 2. Version check endpoint used by vps.mthan.net UpdateService.CheckUpdate
    if (pathname === '/dist/version.json' || pathname === '/version.json') {
      if (!hasDriveConfig(env)) {
        return jsonResponse({ error: 'Storage not configured' }, 503, 'no-store');
      }
      try {
        const manifest = await fetchLatestManifest(env);
        if (!manifest) {
          return jsonResponse({ error: 'No release published yet' }, 404, 'no-store');
        }
        return jsonResponse(
          { version: manifest.version, buildTime: manifest.buildTime },
          200,
          'no-cache, max-age=0'
        );
      } catch (err) {
        return jsonResponse(
          { error: err instanceof Error ? err.message : 'Failed to fetch version' },
          502,
          'no-store'
        );
      }
    }

    // 3. Installer script: GET /install.sh
    if (pathname === '/install.sh') {
      if (!hasDriveConfig(env)) {
        return new Response('Storage not configured', { status: 503 });
      }
      try {
        const manifest = await fetchLatestManifest(env);
        const file = manifest?.files?.['install.sh'];
        if (!file?.driveFileId) {
          return new Response('install.sh not found in latest release', { status: 404 });
        }
        return await streamDriveFile(env, file.driveFileId, 'install.sh', request, 'no-cache, max-age=0');
      } catch (err) {
        return new Response(err instanceof Error ? err.message : 'Failed to fetch install.sh', { status: 502 });
      }
    }

    // 4. Latest dist artifacts: GET /dist/<filename>
    if (pathname.startsWith('/dist/')) {
      const filename = pathname.slice('/dist/'.length);
      if (!ALLOWED_DIST_FILES.has(filename)) {
        return new Response('Not Found', { status: 404 });
      }
      if (!hasDriveConfig(env)) {
        return new Response('Storage not configured', { status: 503 });
      }
      try {
        const manifest = await fetchLatestManifest(env);
        const file = manifest?.files?.[filename];
        if (!file?.driveFileId) {
          return new Response(`${filename} not found in latest release`, { status: 404 });
        }
        return await streamDriveFile(env, file.driveFileId, filename, request, 'public, max-age=60');
      } catch (err) {
        return new Response(err instanceof Error ? err.message : 'Failed to fetch artifact', { status: 502 });
      }
    }

    // 5. Historical build artifacts: GET /releases/<buildId>/<filename>
    const releaseMatch = pathname.match(/^\/releases\/([0-9]{8}-[0-9]{6})\/([A-Za-z0-9._-]+)$/);
    if (releaseMatch) {
      const [, buildId, filename] = releaseMatch;
      if (!ALLOWED_DIST_FILES.has(filename)) {
        return new Response('Not Found', { status: 404 });
      }
      if (!hasDriveConfig(env)) {
        return new Response('Storage not configured', { status: 503 });
      }
      try {
        const accessToken = await getDriveAccessToken(env);
        const buildFolder = await driveFindChild(
          accessToken,
          env.GDRIVE_FOLDER_ID,
          buildId,
          'application/vnd.google-apps.folder'
        );
        if (!buildFolder) {
          return new Response(`Build ${buildId} not found`, { status: 404 });
        }
        const target = await driveFindChild(accessToken, buildFolder.id, filename);
        if (!target) {
          return new Response(`${filename} not found in build ${buildId}`, { status: 404 });
        }
        return await streamDriveFile(
          env,
          target.id,
          filename,
          request,
          'public, max-age=31536000, immutable'
        );
      } catch (err) {
        return new Response(err instanceof Error ? err.message : 'Failed to fetch release file', { status: 502 });
      }
    }

    // 6. Static one-screen landing page
    return env.ASSETS.fetch(request);
  },
};
