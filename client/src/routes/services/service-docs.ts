export interface ServiceDocSnippet {
    label?: string;
    code: string;
}

export interface ServiceDocSection {
    title: string;
    description?: string;
    snippets?: ServiceDocSnippet[];
    notes?: string[];
}

export interface ServiceEnvDoc {
    key: string;
    defaultValue: string;
    description: string;
}

export interface ServiceDocumentation {
    overview: string;
    sections: ServiceDocSection[];
    envVars: ServiceEnvDoc[];
}

export const SERVICE_DOCS: Record<string, ServiceDocumentation> = {
    bridges: {
        overview:
            "Token-gated reverse tunnel server over WebSockets. Expose local HTTP apps, WebSockets, or SSH servers behind NAT without opening inbound firewall ports.",
        sections: [
            {
                title: "1. Expose via Vhost",
                description:
                    "Create a reverse proxy in Vhosts pointing your domain (e.g. bgs.mthan.net) to http://127.0.0.1:2206 with WebSockets enabled, then verify health:",
                snippets: [
                    {
                        label: "Health check",
                        code: "curl -sS http://127.0.0.1:2206/health",
                    },
                ],
            },
            {
                title: "2. Create a Bridge & Issue Access Token",
                description:
                    "Read ADMIN_TOKEN from .env, create a bridge to obtain its client_token (clt_...), and issue a user token (usr_...) for browser or SSH access:",
                snippets: [
                    {
                        label: "Create bridge",
                        code: `curl -X POST http://127.0.0.1:2206/api/admin/bridges \\
  -H "Authorization: Bearer <ADMIN_TOKEN>" \\
  -H "Content-Type: application/json" \\
  -d '{"name":"office-node"}'`,
                    },
                    {
                        label: "Issue user token",
                        code: `curl -X POST http://127.0.0.1:2206/api/admin/bridges/<BRIDGE_ID>/tokens \\
  -H "Authorization: Bearer <ADMIN_TOKEN>" \\
  -H "Content-Type: application/json" \\
  -d '{"label":"browser","expires_in_secs":86400}'`,
                    },
                ],
            },
            {
                title: "3. Connect Client Agent & Access",
                description:
                    "Run the client binary on the target machine to forward a local port, then open https://<domain>/t/<USER_TOKEN> in a browser or tunnel SSH:",
                snippets: [
                    {
                        label: "Client agent (HTTP / WS / SSH target)",
                        code: `mthan-bridge client \\
  --url "wss://bgs.mthan.net/ws/client?token=<CLIENT_TOKEN>" \\
  --target 127.0.0.1:8080`,
                    },
                    {
                        label: "SSH via ProxyCommand",
                        code: `ssh -o ProxyCommand="mthan-bridge proxy wss://bgs.mthan.net/t/<USER_TOKEN>" user@target`,
                    },
                ],
            },
        ],
        envVars: [
            {
                key: "BIND_ADDR",
                defaultValue: "0.0.0.0:2206",
                description: "Listen address and port for the bridge daemon.",
            },
            {
                key: "ADMIN_TOKEN",
                defaultValue: "(auto-generated)",
                description: "Bearer token required for /api/admin/* endpoints.",
            },
            {
                key: "STATE_FILE",
                defaultValue: "bridges-state.json",
                description: "JSON file used to persist bridges and user tokens across restarts.",
            },
            {
                key: "RUST_LOG",
                defaultValue: "info",
                description: "Log verbosity (error, warn, info, debug, trace).",
            },
        ],
    },
    databases: {
        overview:
            "Unified HTTP gateway for managing and querying SQLite and PostgreSQL databases with per-database bearer tokens.",
        sections: [
            {
                title: "1. Verify Gateway & Expose via Vhost",
                description:
                    "By default the gateway binds to 127.0.0.1:8787. Optionally map a Vhost (e.g. dbs.mthan.net) to http://127.0.0.1:8787.",
                snippets: [
                    {
                        label: "Health check",
                        code: "curl -sS http://127.0.0.1:8787/health",
                    },
                ],
            },
            {
                title: "2. Create & List Databases (Admin API)",
                description:
                    "Use ADMIN_TOKEN from .env to register a managed SQLite file or an external PostgreSQL connection:",
                snippets: [
                    {
                        label: "Create SQLite database",
                        code: `curl -X POST http://127.0.0.1:8787/api/admin/dbs \\
  -H "Authorization: Bearer <ADMIN_TOKEN>" \\
  -H "Content-Type: application/json" \\
  -d '{"name":"analytics","engine":"sqlite"}'`,
                    },
                    {
                        label: "List registered databases",
                        code: `curl -sS http://127.0.0.1:8787/api/admin/dbs \\
  -H "Authorization: Bearer <ADMIN_TOKEN>"`,
                    },
                ],
            },
            {
                title: "3. Browse Tables & Run SQL",
                description:
                    "Authenticate with the database's UUID and its issued bearer token to inspect schema or run parameterized SQL:",
                snippets: [
                    {
                        label: "List tables",
                        code: `curl -sS http://127.0.0.1:8787/<DB_UUID>/tables \\
  -H "Authorization: Bearer <DB_TOKEN>"`,
                    },
                    {
                        label: "Run read query (/query) or write (/exec)",
                        code: `curl -X POST http://127.0.0.1:8787/<DB_UUID>/query \\
  -H "Authorization: Bearer <DB_TOKEN>" \\
  -H "Content-Type: application/json" \\
  -d '{"sql":"SELECT * FROM users LIMIT 10","params":[]}'`,
                    },
                ],
            },
        ],
        envVars: [
            {
                key: "HOST",
                defaultValue: "127.0.0.1",
                description: "Interface address the HTTP gateway binds to.",
            },
            {
                key: "PORT",
                defaultValue: "8787",
                description: "Listening TCP port.",
            },
            {
                key: "SQLITE_DBS_DIR",
                defaultValue: "/opt/mthan-services/databases/data",
                description: "Directory where managed SQLite database files are stored.",
            },
            {
                key: "ADMIN_TOKEN",
                defaultValue: "(auto-generated)",
                description: "Bearer token required for /api/admin/* management routes.",
            },
        ],
    },
    ntfy: {
        overview:
            "Self-hosted ntfy.sh HTTP pub-sub push notification server. Send notifications to phones or browsers with a single HTTP POST request.",
        sections: [
            {
                title: "1. Attach a Domain & Set Base URL",
                description:
                    "Create a Vhost (e.g. ntfy.mthan.net) proxying to http://127.0.0.1:2586, then update NTFY_BASE_URL in .env and click Save & Restart.",
                snippets: [
                    {
                        label: "Recommended .env update",
                        code: `NTFY_BASE_URL=https://ntfy.mthan.net`,
                    },
                ],
                notes: [
                    "For iOS background push notifications on a self-hosted server, also add NTFY_UPSTREAM_BASE_URL=https://ntfy.sh to .env.",
                ],
            },
            {
                title: "2. Publish Notifications",
                description:
                    "POST any message body to /<topic>. Subscribe to the same topic in the web UI (https://ntfy.mthan.net) or the ntfy mobile app (set Default Server to your domain).",
                snippets: [
                    {
                        label: "Send via curl",
                        code: `curl -H "Title: VPS Alert" \\
  -H "Priority: high" \\
  -H "Tags: warning" \\
  -d "Deployment finished successfully" \\
  https://ntfy.mthan.net/alerts`,
                    },
                    {
                        label: "Send via fetch (JS / TS)",
                        code: `await fetch("https://ntfy.mthan.net/alerts", {
  method: "POST",
  headers: { Title: "New Event", Priority: "default" },
  body: "Order #1024 completed",
});`,
                    },
                ],
            },
            {
                title: "3. Lock Down Public Access (Recommended)",
                description:
                    "Change NTFY_AUTH_DEFAULT_ACCESS=deny-all in .env and restart, then create an admin account and access token on the VPS:",
                snippets: [
                    {
                        label: "Create admin user & bearer token",
                        code: `NTFY_AUTH_FILE=/opt/mthan-services/ntfy/user.db /opt/mthan-services/ntfy/mthan-ntfy user add --role=admin admin
NTFY_AUTH_FILE=/opt/mthan-services/ntfy/user.db /opt/mthan-services/ntfy/mthan-ntfy token add admin`,
                    },
                    {
                        label: "Publish with token",
                        code: `curl -H "Authorization: Bearer tk_xxxxxxxx" \\
  -d "Private notification" \\
  https://ntfy.mthan.net/alerts`,
                    },
                ],
            },
        ],
        envVars: [
            {
                key: "NTFY_LISTEN_HTTP",
                defaultValue: "0.0.0.0:2586",
                description: "HTTP listen address and port.",
            },
            {
                key: "NTFY_BASE_URL",
                defaultValue: "http://localhost:2586",
                description: "Public URL used for web UI links, attachments, and mobile apps.",
            },
            {
                key: "NTFY_AUTH_DEFAULT_ACCESS",
                defaultValue: "read-write",
                description: "Default permission for anonymous users (set to deny-all for private servers).",
            },
            {
                key: "NTFY_BEHIND_PROXY",
                defaultValue: "true",
                description: "Trust X-Forwarded-For headers from the reverse proxy.",
            },
            {
                key: "NTFY_UPSTREAM_BASE_URL",
                defaultValue: "(unset)",
                description: "Set to https://ntfy.sh to enable instant iOS push wakeups.",
            },
        ],
    },
};
