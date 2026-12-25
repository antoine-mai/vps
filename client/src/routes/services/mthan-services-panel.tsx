import { useState } from "react";
import {
    AlertCircle,
    ArrowUpCircle,
    BookOpen,
    Check,
    CheckCircle2,
    Copy,
    Download,
    FileCode2,
    Folder,
    Loader2,
    Play,
    RotateCw,
    Save,
    Server,
    Square,
    Terminal,
    Trash2,
    X,
} from "lucide-react";

import { Button } from "_layouts/_components/ui/button";
import { SERVICE_DOCS } from "./service-docs";

export type NativeService = {
    id: string;
    name: string;
    description: string;
    binaryName: string;
    binaryPath: string;
    serviceUnit: string;
    envPath: string;
    versionPath: string;
    defaultPort: number;
    installed: boolean;
    running: boolean;
    enabled: boolean;
    localVersion: string;
    localBuildTime: string;
    remoteVersion: string;
    remoteBuildTime: string;
    updateAvailable: boolean;
};

interface NativeServiceDetailProps {
    service: NativeService;
    onRefresh: () => Promise<void>;
}

export default function NativeServiceDetail({ service, onRefresh }: NativeServiceDetailProps) {
    const [error, setError] = useState("");
    const [busyAction, setBusyAction] = useState<string | null>(null);

    const [logsOpen, setLogsOpen] = useState(false);
    const [logsText, setLogsText] = useState("");
    const [logsLoading, setLogsLoading] = useState(false);

    const [envOpen, setEnvOpen] = useState(false);
    const [envPath, setEnvPath] = useState(service.envPath);
    const [envContent, setEnvContent] = useState("");
    const [envLoading, setEnvLoading] = useState(false);
    const [envSaving, setEnvSaving] = useState(false);
    const [envError, setEnvError] = useState("");
    const [copiedKey, setCopiedKey] = useState<string | null>(null);

    const copySnippet = (key: string, text: string) => {
        if (navigator.clipboard) {
            void navigator.clipboard.writeText(text);
        }
        setCopiedKey(key);
        setTimeout(() => {
            setCopiedKey((prev) => (prev === key ? null : prev));
        }, 1800);
    };

    const doc = SERVICE_DOCS[service.id];

    const runAction = async (action: string) => {
        if (
            action === "uninstall" &&
            !window.confirm(`Uninstall ${service.name}? Existing data and .env files will be preserved.`)
        ) {
            return;
        }
        setBusyAction(action);
        setError("");
        try {
            const res = await fetch("/post/mthan-services/action", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ id: service.id, action }),
            });
            if (!res.ok) {
                throw new Error((await res.text()) || `Failed to ${action} ${service.name}`);
            }
            await onRefresh();
        } catch (err) {
            setError(err instanceof Error ? err.message : `Failed to ${action} ${service.name}`);
        } finally {
            setBusyAction(null);
        }
    };

    const openLogs = async () => {
        setLogsOpen(true);
        setLogsText("");
        setLogsLoading(true);
        try {
            const res = await fetch(
                `/post/mthan-services/logs?id=${encodeURIComponent(service.id)}&lines=150`,
                { cache: "no-store" }
            );
            if (!res.ok) throw new Error((await res.text()) || "Failed to load logs");
            const data = await res.json();
            setLogsText(data.logs || "No journal entries yet.");
        } catch (err) {
            setLogsText(err instanceof Error ? err.message : "Failed to load logs");
        } finally {
            setLogsLoading(false);
        }
    };

    const openEnv = async () => {
        setEnvOpen(true);
        setEnvPath(service.envPath);
        setEnvContent("");
        setEnvError("");
        setEnvLoading(true);
        try {
            const res = await fetch(
                `/post/mthan-services/env?id=${encodeURIComponent(service.id)}`,
                { cache: "no-store" }
            );
            if (!res.ok) throw new Error((await res.text()) || "Failed to load .env");
            const data = await res.json();
            setEnvPath(data.path || service.envPath);
            setEnvContent(data.content || "");
        } catch (err) {
            setEnvError(err instanceof Error ? err.message : "Failed to load .env");
        } finally {
            setEnvLoading(false);
        }
    };

    const saveEnv = async (restart: boolean) => {
        setEnvSaving(true);
        setEnvError("");
        try {
            const res = await fetch(
                `/post/mthan-services/env?id=${encodeURIComponent(service.id)}`,
                {
                    method: "PUT",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ content: envContent, restart }),
                }
            );
            if (!res.ok) throw new Error((await res.text()) || "Failed to save .env");
            setEnvOpen(false);
            await onRefresh();
        } catch (err) {
            setEnvError(err instanceof Error ? err.message : "Failed to save .env");
        } finally {
            setEnvSaving(false);
        }
    };

    const isBusy = busyAction !== null;

    return (
        <div className="flex-1 space-y-5 p-6">
            {error && (
                <div className="flex items-center gap-2 rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-xs text-destructive">
                    <AlertCircle className="h-4 w-4 shrink-0" />
                    <span className="break-all">{error}</span>
                </div>
            )}

            {/* Header Section */}
            <div className="flex flex-wrap items-center justify-between gap-4 border-b border-border pb-5">
                <div className="flex items-center gap-3">
                    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                        <Server className="h-5 w-5" />
                    </div>
                    <div className="min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                            <h2 className="text-lg font-bold tracking-tight text-foreground">
                                {service.name}
                            </h2>
                            {service.installed ? (
                                <span
                                    className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium ${
                                        service.running
                                            ? "border border-emerald-500/20 bg-emerald-500/10 text-emerald-500"
                                            : "border border-border bg-muted text-muted-foreground"
                                    }`}
                                >
                                    {service.running ? (
                                        <CheckCircle2 className="h-3 w-3" />
                                    ) : (
                                        <Square className="h-3 w-3" />
                                    )}
                                    {service.running ? "Running" : "Stopped"}
                                </span>
                            ) : (
                                <span className="rounded-full border border-border bg-muted/60 px-2 py-0.5 text-[11px] text-muted-foreground">
                                    Not installed
                                </span>
                            )}
                            {service.updateAvailable && (
                                <span className="inline-flex items-center gap-1 rounded-full border border-amber-500/30 bg-amber-500/10 px-2 py-0.5 text-[11px] font-medium text-amber-500">
                                    <ArrowUpCircle className="h-3 w-3" />
                                    Update available
                                </span>
                            )}
                            <span className="rounded border border-border bg-muted/60 px-2 py-0.5 font-mono text-[11px] text-muted-foreground">
                                systemd ({service.serviceUnit})
                            </span>
                        </div>
                        <p className="mt-1 text-xs text-muted-foreground">{service.description}</p>
                    </div>
                </div>

                {/* Actions Toolbar */}
                <div className="flex flex-wrap items-center gap-2">
                    {!service.installed ? (
                        <Button size="sm" disabled={isBusy} onClick={() => runAction("install")}>
                            {busyAction === "install" ? (
                                <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                            ) : (
                                <Download className="mr-1.5 h-3.5 w-3.5" />
                            )}
                            Install
                        </Button>
                    ) : (
                        <>
                            {service.running ? (
                                <Button size="sm" variant="outline" disabled={isBusy} onClick={() => runAction("stop")}>
                                    <Square className="mr-1.5 h-3.5 w-3.5" />
                                    Stop
                                </Button>
                            ) : (
                                <Button size="sm" disabled={isBusy} onClick={() => runAction("start")}>
                                    <Play className="mr-1.5 h-3.5 w-3.5" />
                                    Start
                                </Button>
                            )}
                            <Button size="sm" variant="outline" disabled={isBusy} onClick={() => runAction("restart")}>
                                <RotateCw className="mr-1.5 h-3.5 w-3.5" />
                                Restart
                            </Button>
                            <Button
                                size="sm"
                                variant={service.updateAvailable ? "default" : "outline"}
                                disabled={isBusy}
                                onClick={() => runAction("update")}
                            >
                                {busyAction === "update" ? (
                                    <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                                ) : (
                                    <ArrowUpCircle className="mr-1.5 h-3.5 w-3.5" />
                                )}
                                {service.updateAvailable ? "Update" : "Reinstall"}
                            </Button>
                            <Button size="sm" variant="outline" disabled={isBusy} onClick={openEnv}>
                                <FileCode2 className="mr-1.5 h-3.5 w-3.5" />
                                .env
                            </Button>
                            <Button size="sm" variant="outline" disabled={isBusy} onClick={openLogs}>
                                <Terminal className="mr-1.5 h-3.5 w-3.5" />
                                Logs
                            </Button>
                            <Button
                                size="sm"
                                variant="ghost"
                                className="text-destructive hover:bg-destructive/10 hover:text-destructive"
                                disabled={isBusy}
                                onClick={() => runAction("uninstall")}
                            >
                                <Trash2 className="mr-1.5 h-3.5 w-3.5" />
                                Remove
                            </Button>
                        </>
                    )}
                </div>
            </div>

            {/* Info Table */}
            <div className="rounded-lg border border-border bg-card overflow-hidden">
                <div className="divide-y divide-border text-xs">
                    <div className="grid grid-cols-3 gap-4 px-4 py-3">
                        <span className="text-muted-foreground">Directory</span>
                        <span className="col-span-2 flex items-center gap-1.5 font-mono text-foreground">
                            <Folder className="h-3.5 w-3.5 text-muted-foreground" />
                            /opt/mthan-services/{service.id}
                        </span>
                    </div>
                    <div className="grid grid-cols-3 gap-4 px-4 py-3">
                        <span className="text-muted-foreground">Binary</span>
                        <span className="col-span-2 font-mono text-foreground">{service.binaryPath}</span>
                    </div>
                    <div className="grid grid-cols-3 gap-4 px-4 py-3">
                        <span className="text-muted-foreground">Env File</span>
                        <span className="col-span-2 font-mono text-foreground">{service.envPath}</span>
                    </div>
                    <div className="grid grid-cols-3 gap-4 px-4 py-3">
                        <span className="text-muted-foreground">Default Port</span>
                        <span className="col-span-2 font-mono tabular-nums text-foreground">:{service.defaultPort}</span>
                    </div>
                    <div className="grid grid-cols-3 gap-4 px-4 py-3">
                        <span className="text-muted-foreground">Installed Version</span>
                        <span className="col-span-2 font-mono tabular-nums text-foreground">
                            {service.installed ? service.localVersion || "installed" : "Not installed"}
                        </span>
                    </div>
                    <div className="grid grid-cols-3 gap-4 px-4 py-3">
                        <span className="text-muted-foreground">Latest Version</span>
                        <span className="col-span-2 font-mono tabular-nums text-foreground">
                            {service.remoteVersion || "—"}
                        </span>
                    </div>
                </div>
            </div>

            {/* Usage Guide / Documentation */}
            {doc && (
                <div className="rounded-lg border border-border bg-card overflow-hidden">
                    <div className="flex items-center justify-between border-b border-border bg-muted/30 px-4 py-3">
                        <div className="flex items-center gap-2">
                            <BookOpen className="h-4 w-4 text-primary" />
                            <h3 className="text-xs font-semibold uppercase tracking-wider text-foreground">
                                Usage Guide
                            </h3>
                        </div>
                        <span className="font-mono text-[11px] text-muted-foreground">
                            {service.binaryName} · :{service.defaultPort}
                        </span>
                    </div>

                    <div className="space-y-5 p-4 text-xs">
                        <p className="leading-relaxed text-muted-foreground">{doc.overview}</p>

                        <div className="space-y-4">
                            {doc.sections.map((section, sIdx) => (
                                <div key={section.title} className="space-y-2">
                                    <h4 className="font-semibold text-foreground">{section.title}</h4>
                                    {section.description && (
                                        <p className="leading-relaxed text-muted-foreground">
                                            {section.description}
                                        </p>
                                    )}
                                    {section.snippets && section.snippets.length > 0 && (
                                        <div className="space-y-2">
                                            {section.snippets.map((snippet, cIdx) => {
                                                const key = `${service.id}-${sIdx}-${cIdx}`;
                                                const copied = copiedKey === key;
                                                return (
                                                    <div
                                                        key={key}
                                                        className="overflow-hidden rounded-md border border-border bg-zinc-950"
                                                    >
                                                        <div className="flex items-center justify-between border-b border-zinc-800/80 bg-zinc-900/70 px-3 py-1.5">
                                                            <span className="text-[11px] font-medium text-zinc-400">
                                                                {snippet.label || "Command"}
                                                            </span>
                                                            <button
                                                                type="button"
                                                                onClick={() => copySnippet(key, snippet.code)}
                                                                className="inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-[11px] text-zinc-400 transition-colors hover:bg-zinc-800 hover:text-zinc-100"
                                                            >
                                                                {copied ? (
                                                                    <>
                                                                        <Check className="h-3 w-3 text-emerald-400" />
                                                                        <span className="text-emerald-400">Copied</span>
                                                                    </>
                                                                ) : (
                                                                    <>
                                                                        <Copy className="h-3 w-3" />
                                                                        <span>Copy</span>
                                                                    </>
                                                                )}
                                                            </button>
                                                        </div>
                                                        <pre className="overflow-x-auto p-3 font-mono text-[11px] leading-relaxed text-zinc-200">
                                                            {snippet.code}
                                                        </pre>
                                                    </div>
                                                );
                                            })}
                                        </div>
                                    )}
                                    {section.notes && section.notes.length > 0 && (
                                        <ul className="space-y-1 pl-4 text-[11px] text-muted-foreground list-disc">
                                            {section.notes.map((note) => (
                                                <li key={note}>{note}</li>
                                            ))}
                                        </ul>
                                    )}
                                </div>
                            ))}
                        </div>

                        {doc.envVars.length > 0 && (
                            <div className="space-y-2 border-t border-border pt-4">
                                <h4 className="font-semibold text-foreground">
                                    Environment Variables ({service.envPath})
                                </h4>
                                <div className="overflow-x-auto rounded-md border border-border">
                                    <table className="w-full text-left text-[11px]">
                                        <thead>
                                            <tr className="border-b border-border bg-muted/40 text-muted-foreground">
                                                <th className="px-3 py-2 font-medium">Variable</th>
                                                <th className="px-3 py-2 font-medium">Default</th>
                                                <th className="px-3 py-2 font-medium">Description</th>
                                            </tr>
                                        </thead>
                                        <tbody className="divide-y divide-border">
                                            {doc.envVars.map((env) => (
                                                <tr key={env.key}>
                                                    <td className="px-3 py-2 font-mono font-medium text-foreground whitespace-nowrap">
                                                        {env.key}
                                                    </td>
                                                    <td className="px-3 py-2 font-mono text-muted-foreground whitespace-nowrap">
                                                        {env.defaultValue}
                                                    </td>
                                                    <td className="px-3 py-2 text-muted-foreground">
                                                        {env.description}
                                                    </td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        )}
                    </div>
                </div>
            )}

            {/* Logs Modal */}
            {logsOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                    <div className="flex max-h-[80vh] w-full max-w-3xl flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg">
                        <div className="flex items-center justify-between border-b border-border px-4 py-3">
                            <div className="text-sm font-semibold">
                                {service.name} — Logs ({service.serviceUnit})
                            </div>
                            <button
                                onClick={() => setLogsOpen(false)}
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
            {envOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                    <div className="flex max-h-[80vh] w-full max-w-2xl flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg">
                        <div className="flex items-center justify-between border-b border-border px-4 py-3">
                            <div>
                                <div className="text-sm font-semibold">{service.name} — .env</div>
                                <div className="font-mono text-[11px] text-muted-foreground">{envPath}</div>
                            </div>
                            <button
                                onClick={() => setEnvOpen(false)}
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
                            <Button size="sm" variant="outline" onClick={() => setEnvOpen(false)} disabled={envSaving}>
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
