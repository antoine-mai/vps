import { useCallback, useEffect, useState } from "react";
import {
    AlertCircle,
    ArrowUpCircle,
    CheckCircle2,
    Download,
    FileCode2,
    Loader2,
    Play,
    RefreshCw,
    RotateCw,
    Save,
    Server,
    Square,
    Terminal,
    Trash2,
    X,
} from "lucide-react";

import { Button } from "_layouts/_components/ui/button";

export type MThanService = {
    id: string;
    name: string;
    domain: string;
    description: string;
    binaryName: string;
    binaryPath: string;
    serviceUnit: string;
    envPath: string;
    versionPath: string;
    defaultPort: number;
    installUrl: string;
    versionUrl: string;
    installed: boolean;
    running: boolean;
    enabled: boolean;
    localVersion: string;
    localBuildTime: string;
    remoteVersion: string;
    remoteBuildTime: string;
    updateAvailable: boolean;
};

export default function MThanServicesPanel() {
    const [items, setItems] = useState<MThanService[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [busyKey, setBusyKey] = useState<string | null>(null);

    const [logsTarget, setLogsTarget] = useState<MThanService | null>(null);
    const [logsText, setLogsText] = useState("");
    const [logsLoading, setLogsLoading] = useState(false);

    const [envTarget, setEnvTarget] = useState<MThanService | null>(null);
    const [envPath, setEnvPath] = useState("");
    const [envContent, setEnvContent] = useState("");
    const [envLoading, setEnvLoading] = useState(false);
    const [envSaving, setEnvSaving] = useState(false);
    const [envError, setEnvError] = useState("");

    const fetchList = useCallback(async () => {
        setLoading(true);
        setError("");
        try {
            const res = await fetch("/post/mthan-services", { cache: "no-store" });
            if (!res.ok) throw new Error((await res.text()) || "Failed to load MThan services");
            const data = await res.json();
            setItems(data.services || []);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Failed to load MThan services");
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        fetchList();
    }, [fetchList]);

    const runAction = async (svc: MThanService, action: string) => {
        if (action === "uninstall" && !window.confirm(`Uninstall ${svc.name}? Existing data and env files will be preserved.`)) {
            return;
        }
        setBusyKey(`${svc.id}:${action}`);
        setError("");
        try {
            const res = await fetch("/post/mthan-services/action", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ id: svc.id, action }),
            });
            if (!res.ok) {
                throw new Error((await res.text()) || `Failed to ${action} ${svc.name}`);
            }
            await fetchList();
        } catch (err) {
            setError(err instanceof Error ? err.message : `Failed to ${action} ${svc.name}`);
        } finally {
            setBusyKey(null);
        }
    };

    const openLogs = async (svc: MThanService) => {
        setLogsTarget(svc);
        setLogsText("");
        setLogsLoading(true);
        try {
            const res = await fetch(`/post/mthan-services/logs?id=${encodeURIComponent(svc.id)}&lines=150`, {
                cache: "no-store",
            });
            if (!res.ok) throw new Error((await res.text()) || "Failed to load logs");
            const data = await res.json();
            setLogsText(data.logs || "No journal entries yet.");
        } catch (err) {
            setLogsText(err instanceof Error ? err.message : "Failed to load logs");
        } finally {
            setLogsLoading(false);
        }
    };

    const openEnv = async (svc: MThanService) => {
        setEnvTarget(svc);
        setEnvPath(svc.envPath);
        setEnvContent("");
        setEnvError("");
        setEnvLoading(true);
        try {
            const res = await fetch(`/post/mthan-services/env?id=${encodeURIComponent(svc.id)}`, {
                cache: "no-store",
            });
            if (!res.ok) throw new Error((await res.text()) || "Failed to load env file");
            const data = await res.json();
            setEnvPath(data.path || svc.envPath);
            setEnvContent(data.content || "");
        } catch (err) {
            setEnvError(err instanceof Error ? err.message : "Failed to load env file");
        } finally {
            setEnvLoading(false);
        }
    };

    const saveEnv = async (restart: boolean) => {
        if (!envTarget) return;
        setEnvSaving(true);
        setEnvError("");
        try {
            const res = await fetch(`/post/mthan-services/env?id=${encodeURIComponent(envTarget.id)}`, {
                method: "PUT",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ content: envContent, restart }),
            });
            if (!res.ok) throw new Error((await res.text()) || "Failed to save env file");
            setEnvTarget(null);
            await fetchList();
        } catch (err) {
            setEnvError(err instanceof Error ? err.message : "Failed to save env file");
        } finally {
            setEnvSaving(false);
        }
    };

    return (
        <div className="flex-1 space-y-5 p-6">
            <div className="flex flex-wrap items-center justify-between gap-3 border-b border-border pb-4">
                <div>
                    <h2 className="text-lg font-bold tracking-tight text-foreground">MThan VPS Services</h2>
                    <p className="mt-0.5 text-xs text-muted-foreground">
                        Install, update, and manage official native binaries directly from vps.mthan.net/service/*.
                    </p>
                </div>
                <Button size="sm" variant="outline" onClick={fetchList} disabled={loading}>
                    <RefreshCw className={`mr-1.5 h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
                    Refresh
                </Button>
            </div>

            {error && (
                <div className="flex items-center gap-2 rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-xs text-destructive">
                    <AlertCircle className="h-4 w-4 shrink-0" />
                    <span className="break-all">{error}</span>
                </div>
            )}

            {loading && items.length === 0 ? (
                <div className="flex items-center justify-center py-16 text-muted-foreground">
                    <Loader2 className="h-5 w-5 animate-spin" />
                </div>
            ) : (
                <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
                    {items.map((svc) => {
                        const isBusy = busyKey?.startsWith(`${svc.id}:`) ?? false;
                        return (
                            <div
                                key={svc.id}
                                className="flex flex-col justify-between rounded-lg border border-border bg-card p-5"
                            >
                                <div>
                                    <div className="flex items-start justify-between gap-3">
                                        <div className="flex items-center gap-3">
                                            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md border border-border bg-muted/50 text-foreground">
                                                <Server className="h-4 w-4" />
                                            </div>
                                            <div>
                                                <div className="flex flex-wrap items-center gap-2">
                                                    <h3 className="text-sm font-semibold text-foreground">{svc.name}</h3>
                                                    {svc.installed ? (
                                                        <span
                                                            className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium ${
                                                                svc.running
                                                                    ? "border border-emerald-500/20 bg-emerald-500/10 text-emerald-500"
                                                                    : "border border-border bg-muted text-muted-foreground"
                                                            }`}
                                                        >
                                                            {svc.running ? (
                                                                <CheckCircle2 className="h-3 w-3" />
                                                            ) : (
                                                                <Square className="h-3 w-3" />
                                                            )}
                                                            {svc.running ? "Running" : "Stopped"}
                                                        </span>
                                                    ) : (
                                                        <span className="rounded-full border border-border bg-muted/50 px-2 py-0.5 text-[11px] text-muted-foreground">
                                                            Not installed
                                                        </span>
                                                    )}
                                                    {svc.updateAvailable && (
                                                        <span className="inline-flex items-center gap-1 rounded-full border border-amber-500/30 bg-amber-500/10 px-2 py-0.5 text-[11px] font-medium text-amber-500">
                                                            <ArrowUpCircle className="h-3 w-3" />
                                                            Update available
                                                        </span>
                                                    )}
                                                </div>
                                                <div className="mt-0.5 font-mono text-[11px] text-muted-foreground">
                                                    /opt/mthan-services/{svc.id} · :{svc.defaultPort}
                                                </div>
                                            </div>
                                        </div>
                                    </div>

                                    <p className="mt-3 text-xs leading-relaxed text-muted-foreground">
                                        {svc.description}
                                    </p>

                                    <div className="mt-4 grid grid-cols-2 gap-2 rounded-md border border-border bg-muted/20 p-3 font-mono text-[11px] tabular-nums">
                                        <div>
                                            <div className="text-muted-foreground">Installed</div>
                                            <div className="mt-0.5 truncate text-foreground">
                                                {svc.installed ? svc.localVersion || "unknown" : "—"}
                                            </div>
                                        </div>
                                        <div>
                                            <div className="text-muted-foreground">Latest</div>
                                            <div className="mt-0.5 truncate text-foreground">
                                                {svc.remoteVersion || "—"}
                                            </div>
                                        </div>
                                    </div>
                                </div>

                                <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-border pt-4">
                                    {!svc.installed ? (
                                        <Button
                                            size="sm"
                                            disabled={isBusy}
                                            onClick={() => runAction(svc, "install")}
                                        >
                                            {busyKey === `${svc.id}:install` ? (
                                                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                                            ) : (
                                                <Download className="mr-1.5 h-3.5 w-3.5" />
                                            )}
                                            Install
                                        </Button>
                                    ) : (
                                        <>
                                            {svc.running ? (
                                                <Button
                                                    size="sm"
                                                    variant="outline"
                                                    disabled={isBusy}
                                                    onClick={() => runAction(svc, "stop")}
                                                >
                                                    <Square className="mr-1.5 h-3.5 w-3.5" />
                                                    Stop
                                                </Button>
                                            ) : (
                                                <Button
                                                    size="sm"
                                                    disabled={isBusy}
                                                    onClick={() => runAction(svc, "start")}
                                                >
                                                    <Play className="mr-1.5 h-3.5 w-3.5" />
                                                    Start
                                                </Button>
                                            )}

                                            <Button
                                                size="sm"
                                                variant="outline"
                                                disabled={isBusy}
                                                onClick={() => runAction(svc, "restart")}
                                            >
                                                <RotateCw className="mr-1.5 h-3.5 w-3.5" />
                                                Restart
                                            </Button>

                                            <Button
                                                size="sm"
                                                variant={svc.updateAvailable ? "default" : "outline"}
                                                disabled={isBusy}
                                                onClick={() => runAction(svc, "update")}
                                            >
                                                {busyKey === `${svc.id}:update` ? (
                                                    <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                                                ) : (
                                                    <ArrowUpCircle className="mr-1.5 h-3.5 w-3.5" />
                                                )}
                                                {svc.updateAvailable ? "Update" : "Reinstall"}
                                            </Button>

                                            <Button
                                                size="sm"
                                                variant="outline"
                                                disabled={isBusy}
                                                onClick={() => openEnv(svc)}
                                            >
                                                <FileCode2 className="mr-1.5 h-3.5 w-3.5" />
                                                Env
                                            </Button>

                                            <Button
                                                size="sm"
                                                variant="outline"
                                                disabled={isBusy}
                                                onClick={() => openLogs(svc)}
                                            >
                                                <Terminal className="mr-1.5 h-3.5 w-3.5" />
                                                Logs
                                            </Button>

                                            <Button
                                                size="sm"
                                                variant="ghost"
                                                className="ml-auto text-destructive hover:bg-destructive/10 hover:text-destructive"
                                                disabled={isBusy}
                                                onClick={() => runAction(svc, "uninstall")}
                                                title="Uninstall service"
                                            >
                                                <Trash2 className="h-3.5 w-3.5" />
                                            </Button>
                                        </>
                                    )}
                                </div>
                            </div>
                        );
                    })}
                </div>
            )}

            {/* Logs Modal */}
            {logsTarget && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                    <div className="flex max-h-[80vh] w-full max-w-3xl flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg">
                        <div className="flex items-center justify-between border-b border-border px-4 py-3">
                            <div className="text-sm font-semibold">
                                {logsTarget.name} — Logs ({logsTarget.serviceUnit})
                            </div>
                            <button
                                onClick={() => setLogsTarget(null)}
                                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>
                        <div className="flex-1 overflow-auto bg-zinc-950 p-4 font-mono text-xs text-zinc-200">
                            {logsLoading ? (
                                <div className="flex items-center gap-2 text-zinc-400">
                                    <Loader2 className="h-4 w-4 animate-spin" />
                                    Loading journalctl logs...
                                </div>
                            ) : (
                                <pre className="whitespace-pre-wrap break-words">{logsText}</pre>
                            )}
                        </div>
                    </div>
                </div>
            )}

            {/* Env Modal */}
            {envTarget && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                    <div className="flex max-h-[80vh] w-full max-w-2xl flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg">
                        <div className="flex items-center justify-between border-b border-border px-4 py-3">
                            <div>
                                <div className="text-sm font-semibold">{envTarget.name} — Environment</div>
                                <div className="font-mono text-[11px] text-muted-foreground">{envPath}</div>
                            </div>
                            <button
                                onClick={() => setEnvTarget(null)}
                                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground"
                            >
                                <X className="h-4 w-4" />
                            </button>
                        </div>
                        <div className="flex-1 space-y-3 overflow-auto p-4">
                            {envError && (
                                <div className="rounded border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive">
                                    {envError}
                                </div>
                            )}
                            {envLoading ? (
                                <div className="flex items-center justify-center py-8 text-muted-foreground">
                                    <Loader2 className="h-5 w-5 animate-spin" />
                                </div>
                            ) : (
                                <textarea
                                    value={envContent}
                                    onChange={(e) => setEnvContent(e.target.value)}
                                    rows={12}
                                    spellCheck={false}
                                    className="w-full rounded-md border border-border bg-background p-3 font-mono text-xs text-foreground outline-none focus:border-primary"
                                />
                            )}
                        </div>
                        <div className="flex items-center justify-end gap-2 border-t border-border px-4 py-3">
                            <Button size="sm" variant="outline" onClick={() => setEnvTarget(null)} disabled={envSaving}>
                                Cancel
                            </Button>
                            <Button size="sm" variant="outline" onClick={() => saveEnv(false)} disabled={envSaving || envLoading}>
                                <Save className="mr-1.5 h-3.5 w-3.5" />
                                Save
                            </Button>
                            <Button size="sm" onClick={() => saveEnv(true)} disabled={envSaving || envLoading}>
                                {envSaving ? (
                                    <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                                ) : (
                                    <RotateCw className="mr-1.5 h-3.5 w-3.5" />
                                )}
                                Save &amp; Restart
                            </Button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
