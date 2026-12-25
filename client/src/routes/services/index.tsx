import { useCallback, useEffect, useMemo, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import {
    AlertCircle,
    Box,
    Check,
    CheckCircle2,
    Clock,
    Copy,
    FileCode2,
    FileText,
    Folder,
    Loader2,
    Network,
    Play,
    Plus,
    RefreshCw,
    RotateCw,
    Search,
    Square,
    Terminal,
    Trash2,
    X,
} from "lucide-react";

import DashboardLayout from "_layouts/dashboard";
import { Button } from "_layouts/_components/ui/button";
import { runtime } from "../../runtime";
import NativeServiceDetail, { type NativeService } from "./mthan-services-panel";

export type DockerService = {
    id: string;
    name: string;
    image: string;
    command?: string;
    engine: string;
    owner: string;
    state: string;
    status: string;
    createdAt?: string;
    ports: string[];
    type?: string;
    runtime?: string;
    path?: string;
    relativePath?: string;
};

const DEFAULT_SERVICES_DIR = "/opt/mthan-services";

export default function ServicesRoute() {
    const { id: routeId } = useParams<{ id?: string }>();
    const navigate = useNavigate();

    const [services, setServices] = useState<DockerService[]>([]);
    const [nativeServices, setNativeServices] = useState<NativeService[]>([]);
    const [baseDir, setBaseDir] = useState<string>(DEFAULT_SERVICES_DIR);
    const [selectedId, setSelectedId] = useState<string | null>(routeId || null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const [searchTerm, setSearchTerm] = useState("");

    // Action state
    const [actionLoadingId, setActionLoadingId] = useState<string | null>(null);

    // Create modal state
    const [createModalOpen, setCreateModalOpen] = useState(false);
    const [createName, setCreateName] = useState("");
    const [createImage, setCreateImage] = useState("");
    const [createCommand, setCreateCommand] = useState("");
    const [createRestartPolicy, setCreateRestartPolicy] = useState("always");
    const [createPorts, setCreatePorts] = useState<Array<{ host: string; container: string }>>([]);
    const [createVolumes, setCreateVolumes] = useState<Array<{ host: string; container: string }>>([]);
    const [createEnv, setCreateEnv] = useState<Array<{ key: string; value: string }>>([]);
    const [createLoading, setCreateLoading] = useState(false);
    const [createError, setCreateError] = useState("");

    // Logs modal state
    const [logsModal, setLogsModal] = useState<DockerService | null>(null);
    const [logsContent, setLogsContent] = useState("");
    const [logsLoading, setLogsLoading] = useState(false);
    const [logsCopied, setLogsCopied] = useState(false);

    // Dockerfile / Compose file modal state
    const [dockerfileModal, setDockerfileModal] = useState<DockerService | null>(null);
    const [dockerfilePath, setDockerfilePath] = useState("");
    const [dockerfileContent, setDockerfileContent] = useState("");
    const [dockerfileLoading, setDockerfileLoading] = useState(false);
    const [dockerfileSaving, setDockerfileSaving] = useState(false);
    const [dockerfileError, setDockerfileError] = useState("");

    // Delete modal state
    const [deleteModal, setDeleteModal] = useState<DockerService | null>(null);
    const [deleteLoading, setDeleteLoading] = useState(false);

    // Fetch Docker services and native services from /opt/mthan-services
    const fetchServices = useCallback(async () => {
        setLoading(true);
        setError("");
        try {
            const dockerPromise = fetch("/post/services", { cache: "no-store" })
                .then(async (dockerRes) => {
                    if (dockerRes.ok) {
                        const data = await dockerRes.json();
                        const loaded: DockerService[] = data.services || data.containers || [];
                        setServices(loaded);
                        if (typeof data.baseDir === "string" && data.baseDir.trim()) {
                            setBaseDir(data.baseDir.trim());
                        }
                    }
                });

            const nativePromise = fetch("/post/mthan-services", { cache: "no-store" })
                .then(async (nativeRes) => {
                    if (nativeRes.ok) {
                        const ndata = await nativeRes.json();
                        setNativeServices(ndata.services || []);
                    }
                });

            // Unblock UI as soon as the first endpoint responds, then finish both
            await Promise.race([dockerPromise, nativePromise]).catch(() => {});
            setLoading(false);
            await Promise.allSettled([dockerPromise, nativePromise]);
        } catch (err) {
            setError(err instanceof Error ? err.message : "Failed to load services");
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        if (runtime.isRoot) {
            fetchServices();
        }
    }, [fetchServices]);

    // Filtered services (exclude native service dirs like bridges/databases in /opt/mthan-services)
    const filteredServices = useMemo(() => {
        const nativeIds = new Set(nativeServices.map((n) => n.id.toLowerCase()));
        const dockerOnly = services.filter((s) => !nativeIds.has((s.name || s.id || "").toLowerCase()));
        const term = searchTerm.trim().toLowerCase();
        if (!term) return dockerOnly;
        return dockerOnly.filter(
            (s) =>
                (s.name && s.name.toLowerCase().includes(term)) ||
                (s.image && s.image.toLowerCase().includes(term)) ||
                (s.id && s.id.toLowerCase().includes(term)) ||
                (s.ports && s.ports.some((p) => p.toLowerCase().includes(term)))
        );
    }, [services, nativeServices, searchTerm]);

    // Filtered native services
    const filteredNativeServices = useMemo(() => {
        const term = searchTerm.trim().toLowerCase();
        if (!term) return nativeServices;
        return nativeServices.filter(
            (s) =>
                s.name.toLowerCase().includes(term) ||
                s.id.toLowerCase().includes(term) ||
                s.serviceUnit.toLowerCase().includes(term)
        );
    }, [nativeServices, searchTerm]);

    // Active selected native service
    const selectedNativeService = useMemo(() => {
        const key = selectedId || routeId;
        if (key) {
            const match = nativeServices.find((s) => s.id === key);
            if (match) return match;
        }
        if (!selectedId && !routeId && nativeServices.length > 0 && services.length === 0) {
            return nativeServices[0];
        }
        return null;
    }, [nativeServices, services.length, selectedId, routeId]);

    // Active selected Docker service
    const selectedService = useMemo(() => {
        if (selectedNativeService) return null;
        if (!services.length) return null;
        if (selectedId) {
            const match = services.find((s) => s.name === selectedId || s.id === selectedId);
            if (match) return match;
        }
        if (routeId) {
            const match = services.find((s) => s.name === routeId || s.id === routeId);
            if (match) return match;
        }
        return services[0] || null;
    }, [services, selectedId, routeId, selectedNativeService]);

    // Select service handler
    const handleSelectService = (service: DockerService) => {
        const key = service.name || service.id;
        setSelectedId(key);
        navigate(`/services/${encodeURIComponent(key)}`, { replace: true });
    };

    const handleSelectNativeService = (service: NativeService) => {
        setSelectedId(service.id);
        navigate(`/services/${encodeURIComponent(service.id)}`, { replace: true });
    };

    // Perform service action (start, stop, restart)
    const handleAction = async (service: DockerService, action: "start" | "stop" | "restart") => {
        const targetId = service.name || service.id;
        setActionLoadingId(targetId);
        try {
            const res = await fetch("/post/services/action", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    action,
                    id: targetId,
                }),
            });
            if (!res.ok) {
                const text = await res.text();
                throw new Error(text || `Failed to ${action} service`);
            }
            await fetchServices();
        } catch (err) {
            alert(err instanceof Error ? err.message : `Failed to ${action} service`);
        } finally {
            setActionLoadingId(null);
        }
    };

    // Delete service
    const handleDeleteService = async () => {
        if (!deleteModal) return;
        setDeleteLoading(true);
        const targetId = deleteModal.name || deleteModal.id;
        try {
            const res = await fetch("/post/services/action", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    action: "rm",
                    id: targetId,
                }),
            });
            if (!res.ok) {
                const text = await res.text();
                throw new Error(text || "Failed to delete service");
            }
            setDeleteModal(null);
            await fetchServices();
            setSelectedId(null);
            navigate("/services", { replace: true });
        } catch (err) {
            alert(err instanceof Error ? err.message : "Failed to delete service");
        } finally {
            setDeleteLoading(false);
        }
    };

    // Open Logs
    const handleOpenLogs = async (service: DockerService) => {
        setLogsModal(service);
        setLogsLoading(true);
        setLogsContent("");
        const targetId = service.name || service.id;
        try {
            const res = await fetch(
                `/post/services/logs?id=${encodeURIComponent(targetId)}`,
                { cache: "no-store" }
            );
            if (!res.ok) throw new Error("Failed to load logs");
            const data = await res.json();
            setLogsContent(data.logs || "No logs available.");
        } catch (err) {
            setLogsContent(err instanceof Error ? err.message : "Failed to load logs");
        } finally {
            setLogsLoading(false);
        }
    };

    // Open Dockerfile / Compose definition
    const handleOpenDockerfile = async (service: DockerService) => {
        setDockerfileModal(service);
        setDockerfileLoading(true);
        setDockerfileError("");
        setDockerfileContent("");
        setDockerfilePath(`${service.path || `${baseDir}/${service.name}`}/Dockerfile`);
        const targetId = service.name || service.id;
        try {
            const res = await fetch(
                `/post/services/dockerfile?id=${encodeURIComponent(targetId)}`,
                { cache: "no-store" }
            );
            if (res.status === 404) {
                setDockerfileContent("");
                return;
            }
            if (!res.ok) throw new Error("Failed to load service config file");
            const data = await res.json();
            setDockerfileContent(data.content || "");
            if (data.path) {
                setDockerfilePath(data.path);
            }
        } catch (err) {
            setDockerfileError(err instanceof Error ? err.message : "Failed to load service config file");
        } finally {
            setDockerfileLoading(false);
        }
    };

    // Save Dockerfile / Compose definition
    const handleSaveDockerfile = async () => {
        if (!dockerfileModal) return;
        setDockerfileSaving(true);
        setDockerfileError("");
        const targetId = dockerfileModal.name || dockerfileModal.id;
        try {
            const res = await fetch(
                `/post/services/dockerfile?id=${encodeURIComponent(targetId)}`,
                {
                    method: "PUT",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({ content: dockerfileContent }),
                }
            );
            if (!res.ok) {
                const text = await res.text();
                throw new Error(text || "Failed to save file");
            }
            setDockerfileModal(null);
            await fetchServices();
        } catch (err) {
            setDockerfileError(err instanceof Error ? err.message : "Failed to save file");
        } finally {
            setDockerfileSaving(false);
        }
    };

    // Create Docker Service
    const handleCreateService = async (e: React.FormEvent) => {
        e.preventDefault();
        const trimmedName = createName.trim().toLowerCase();
        const trimmedImage = createImage.trim();

        if (!trimmedName) {
            setCreateError("Service name is required.");
            return;
        }
        if (!/^[a-z0-9_-]+$/.test(trimmedName)) {
            setCreateError("Name can only contain lowercase letters, numbers, hyphens (-), and underscores (_).");
            return;
        }
        if (!trimmedImage) {
            setCreateError("Docker image is required.");
            return;
        }

        setCreateLoading(true);
        setCreateError("");

        try {
            const ports = createPorts
                .filter((p) => p.container.trim())
                .map((p) => (p.host.trim() ? `${p.host.trim()}:${p.container.trim()}` : p.container.trim()));

            const volumes = createVolumes
                .filter((v) => v.container.trim())
                .map((v) => (v.host.trim() ? `${v.host.trim()}:${v.container.trim()}` : v.container.trim()));

            const env: Record<string, string> = {};
            for (const item of createEnv) {
                const k = item.key.trim();
                if (k) env[k] = item.value;
            }

            const payload = {
                name: trimmedName,
                owner: "root",
                type: "docker",
                runtime: "docker",
                image: trimmedImage,
                command: createCommand.trim(),
                restartPolicy: createRestartPolicy,
                ports,
                volumes,
                env,
            };

            const res = await fetch("/post/services/create", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });

            if (!res.ok) {
                const text = await res.text();
                throw new Error(text || "Failed to create Docker service");
            }

            setCreateModalOpen(false);
            setCreateName("");
            setCreateImage("");
            setCreateCommand("");
            setCreatePorts([]);
            setCreateVolumes([]);
            setCreateEnv([]);
            await fetchServices();
            setSelectedId(trimmedName);
            navigate(`/services/${encodeURIComponent(trimmedName)}`, { replace: true });
        } catch (err) {
            setCreateError(err instanceof Error ? err.message : "Failed to create Docker service");
        } finally {
            setCreateLoading(false);
        }
    };

    if (!runtime.isRoot) {
        return (
            <DashboardLayout title="Services" fullWidth>
                <div className="flex flex-col items-center justify-center p-12 text-center">
                    <AlertCircle className="h-12 w-12 text-destructive mb-3" />
                    <h2 className="text-lg font-semibold text-foreground">Access Restricted</h2>
                    <p className="text-xs text-muted-foreground mt-1 max-w-md">
                        System Docker services under {baseDir} are restricted to the root administrator.
                    </p>
                </div>
            </DashboardLayout>
        );
    }

    const isRunning =
        selectedService &&
        (selectedService.state === "running" || selectedService.status?.toLowerCase().startsWith("up"));
    const selectedTargetId = selectedService ? selectedService.name || selectedService.id : "";
    const isBusy = actionLoadingId === selectedTargetId;
    const selectedServiceDir = selectedService
        ? selectedService.path || `${baseDir}/${selectedService.name}`
        : "";

    return (
        <DashboardLayout title="Services" fullWidth>
            <div className="grid h-full grid-cols-1 overflow-hidden md:grid-cols-[200px_1fr]">
                {/* Left Subsidebar */}
                <aside className="flex h-full flex-col overflow-hidden border-r border-border bg-card/60 select-none">
                    {/* Header bar */}
                    <div className="flex h-10 items-center justify-between border-b border-border bg-muted/20 px-3">
                        <span className="flex items-center gap-1.5 text-xs font-semibold text-muted-foreground">
                            <Box className="h-3.5 w-3.5" />
                            Services
                        </span>
                        <div className="flex items-center gap-1">
                            <button
                                onClick={fetchServices}
                                className="rounded p-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                                title="Refresh services"
                                disabled={loading}
                            >
                                <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
                            </button>
                            <button
                                onClick={() => {
                                    setCreateError("");
                                    setCreateModalOpen(true);
                                }}
                                className="rounded p-1 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                                title="Create Docker service"
                            >
                                <Plus className="h-3.5 w-3.5" />
                            </button>
                        </div>
                    </div>

                    {/* Search box */}
                    <div className="border-b border-border p-2">
                        <div className="relative">
                            <Search className="absolute left-2 top-1/2 h-3 w-3 -translate-y-1/2 text-muted-foreground" />
                            <input
                                type="text"
                                value={searchTerm}
                                onChange={(e) => setSearchTerm(e.target.value)}
                                placeholder="Search..."
                                className="h-7 w-full rounded border border-border bg-background pl-6 pr-2 text-xs outline-none focus:border-primary"
                            />
                        </div>
                    </div>

                    {/* Services List */}
                    <div className="flex-1 space-y-0.5 overflow-y-auto p-1.5">
                        {loading && services.length === 0 && nativeServices.length === 0 ? (
                            <div className="flex items-center justify-center py-10 text-muted-foreground">
                                <Loader2 className="h-4 w-4 animate-spin" />
                            </div>
                        ) : filteredServices.length === 0 && filteredNativeServices.length === 0 ? (
                            <div className="p-4 text-center text-xs text-muted-foreground">
                                {searchTerm ? "No matching services" : "No services"}
                            </div>
                        ) : (
                            <>
                                {filteredNativeServices.map((ns) => {
                                    const isCurrent = selectedNativeService?.id === ns.id;
                                    return (
                                        <button
                                            key={ns.id}
                                            type="button"
                                            onClick={() => handleSelectNativeService(ns)}
                                            className={`flex w-full items-center gap-2 rounded px-2.5 py-2 text-left text-xs transition-colors ${
                                                isCurrent
                                                    ? "bg-primary/10 font-semibold text-primary"
                                                    : "text-foreground/80 hover:bg-muted hover:text-foreground"
                                            }`}
                                        >
                                            <span
                                                className={`h-2 w-2 shrink-0 rounded-full ${
                                                    ns.running
                                                        ? "animate-pulse bg-emerald-500"
                                                        : ns.installed
                                                          ? "bg-amber-400"
                                                          : "bg-zinc-500"
                                                }`}
                                            />
                                            <div className="min-w-0 flex-1 truncate">
                                                <div className="truncate font-medium">{ns.name}</div>
                                                <div className="truncate text-[10px] text-muted-foreground">
                                                    {ns.installed ? `:${ns.defaultPort}` : "not installed"}
                                                </div>
                                            </div>
                                        </button>
                                    );
                                })}
                                {filteredServices.map((s) => {
                                const targetId = s.name || s.id;
                                const isCurrent = (selectedService?.name || selectedService?.id) === targetId;
                                const running = s.state === "running" || s.status?.toLowerCase().startsWith("up");

                                return (
                                    <button
                                        key={targetId}
                                        type="button"
                                        onClick={() => handleSelectService(s)}
                                        className={`flex w-full items-center gap-2 rounded px-2.5 py-2 text-left text-xs transition-colors ${
                                            isCurrent
                                                ? "bg-primary/10 font-semibold text-primary"
                                                : "text-foreground/80 hover:bg-muted hover:text-foreground"
                                        }`}
                                    >
                                        <span
                                            className={`h-2 w-2 shrink-0 rounded-full ${
                                                running ? "animate-pulse bg-emerald-500" : "bg-zinc-400"
                                            }`}
                                        />
                                        <div className="min-w-0 flex-1 truncate">
                                            <div className="truncate font-medium">{s.name || targetId}</div>
                                            <div className="truncate text-[10px] text-muted-foreground">
                                                {s.image || "docker"}
                                            </div>
                                        </div>
                                    </button>
                                );
                            })}
                            </>
                        )}
                    </div>
                </aside>

                {/* Right Details Area */}
                <main className="flex h-full flex-col overflow-y-auto bg-background">
                    {selectedNativeService ? (
                        <NativeServiceDetail
                            key={selectedNativeService.id}
                            service={selectedNativeService}
                            onRefresh={fetchServices}
                        />
                    ) : selectedService ? (
                        <div className="flex-1 space-y-5 p-6">
                            {/* Error Banner */}
                            {error && (
                                <div className="flex items-center gap-2 rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-xs text-destructive">
                                    <AlertCircle className="h-4 w-4 shrink-0" />
                                    <span>{error}</span>
                                </div>
                            )}

                            {/* Header Section */}
                            <div className="flex flex-wrap items-center justify-between gap-4 border-b border-border pb-5">
                                <div className="flex items-center gap-3">
                                    <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                                        <Box className="h-5 w-5" />
                                    </div>
                                    <div className="min-w-0">
                                        <div className="flex flex-wrap items-center gap-2">
                                            <h2 className="text-lg font-bold tracking-tight text-foreground">
                                                {selectedService.name}
                                            </h2>
                                            <span
                                                className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-medium ${
                                                    isRunning
                                                        ? "border border-emerald-500/20 bg-emerald-500/10 text-emerald-500"
                                                        : "border border-border bg-muted text-muted-foreground"
                                                }`}
                                            >
                                                {isRunning ? (
                                                    <CheckCircle2 className="h-3 w-3" />
                                                ) : (
                                                    <Square className="h-3 w-3" />
                                                )}
                                                {selectedService.status || (isRunning ? "Running" : "Stopped")}
                                            </span>
                                            <span className="rounded border border-border bg-muted/60 px-2 py-0.5 font-mono text-[11px] text-muted-foreground">
                                                Docker ({selectedService.runtime || "docker"})
                                            </span>
                                        </div>
                                        <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                                            <span>
                                                Image: <code className="font-mono text-foreground">{selectedService.image || "docker"}</code>
                                            </span>
                                            {selectedService.id && selectedService.id !== selectedService.name && (
                                                <span>
                                                    ID: <code className="font-mono text-foreground">{selectedService.id.slice(0, 12)}</code>
                                                </span>
                                            )}
                                        </div>
                                    </div>
                                </div>

                                {/* Actions Toolbar */}
                                <div className="flex flex-wrap items-center gap-2">
                                    {isRunning ? (
                                        <Button
                                            size="sm"
                                            variant="outline"
                                            className="gap-1.5 border-amber-500/20 text-xs text-amber-500 hover:bg-amber-500/10 hover:text-amber-600"
                                            disabled={isBusy}
                                            onClick={() => handleAction(selectedService, "stop")}
                                        >
                                            {isBusy ? (
                                                <Loader2 className="h-3.5 w-3.5 animate-spin" />
                                            ) : (
                                                <Square className="h-3.5 w-3.5 fill-current" />
                                            )}
                                            Stop
                                        </Button>
                                    ) : (
                                        <Button
                                            size="sm"
                                            className="gap-1.5 bg-emerald-600 text-xs text-white hover:bg-emerald-700"
                                            disabled={isBusy}
                                            onClick={() => handleAction(selectedService, "start")}
                                        >
                                            {isBusy ? (
                                                <Loader2 className="h-3.5 w-3.5 animate-spin" />
                                            ) : (
                                                <Play className="h-3.5 w-3.5 fill-current" />
                                            )}
                                            Start
                                        </Button>
                                    )}

                                    <Button
                                        size="sm"
                                        variant="outline"
                                        className="gap-1.5 text-xs"
                                        disabled={isBusy}
                                        onClick={() => handleAction(selectedService, "restart")}
                                        title="Restart service"
                                    >
                                        <RotateCw className="h-3.5 w-3.5" />
                                        Restart
                                    </Button>

                                    <Button
                                        size="sm"
                                        variant="outline"
                                        className="gap-1.5 text-xs"
                                        onClick={() => handleOpenLogs(selectedService)}
                                        title="View service logs"
                                    >
                                        <FileText className="h-3.5 w-3.5" />
                                        Logs
                                    </Button>

                                    <Button
                                        size="sm"
                                        variant="outline"
                                        className="gap-1.5 text-xs"
                                        onClick={() => handleOpenDockerfile(selectedService)}
                                        title={selectedService.runtime === "compose" ? "Edit Compose file" : "Edit Dockerfile"}
                                    >
                                        <FileCode2 className="h-3.5 w-3.5" />
                                        {selectedService.runtime === "compose" ? "Compose" : "Dockerfile"}
                                    </Button>

                                    <Button
                                        size="sm"
                                        variant="outline"
                                        className="gap-1.5 border-destructive/20 text-xs text-destructive hover:bg-destructive/10 hover:text-destructive"
                                        disabled={isBusy}
                                        onClick={() => setDeleteModal(selectedService)}
                                        title="Delete service"
                                    >
                                        <Trash2 className="h-3.5 w-3.5" />
                                        Delete
                                    </Button>
                                </div>
                            </div>

                            {/* Details Grid */}
                            <div className="grid gap-4 md:grid-cols-2">
                                {/* General Information */}
                                <div className="space-y-3 rounded-lg border border-border bg-card p-4">
                                    <div className="flex items-center gap-2 border-b border-border pb-2.5">
                                        <Box className="h-4 w-4 text-primary" />
                                        <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                                            General Information
                                        </h3>
                                    </div>
                                    <div className="space-y-2.5 text-xs">
                                        <div className="flex items-start justify-between gap-4">
                                            <span className="text-muted-foreground">Service Name</span>
                                            <span className="font-mono font-medium text-foreground">{selectedService.name}</span>
                                        </div>
                                        <div className="flex items-start justify-between gap-4">
                                            <span className="text-muted-foreground">Container ID</span>
                                            <span className="break-all text-right font-mono text-[11px] text-foreground">
                                                {selectedService.id && selectedService.id !== selectedService.name ? selectedService.id : "—"}
                                            </span>
                                        </div>
                                        <div className="flex items-start justify-between gap-4">
                                            <span className="text-muted-foreground">Image</span>
                                            <span className="font-mono text-foreground">{selectedService.image || "docker"}</span>
                                        </div>
                                        <div className="flex items-start justify-between gap-4">
                                            <span className="text-muted-foreground">Command</span>
                                            <span className="break-all font-mono text-[11px] text-foreground">
                                                {selectedService.command || "default"}
                                            </span>
                                        </div>
                                        {selectedService.createdAt && (
                                            <div className="flex items-start justify-between gap-4">
                                                <span className="text-muted-foreground">Created</span>
                                                <span className="flex items-center gap-1 font-mono text-[11px] text-foreground">
                                                    <Clock className="h-3 w-3 text-muted-foreground" />
                                                    {selectedService.createdAt}
                                                </span>
                                            </div>
                                        )}
                                    </div>
                                </div>

                                {/* Networking & Ports */}
                                <div className="space-y-3 rounded-lg border border-border bg-card p-4">
                                    <div className="flex items-center gap-2 border-b border-border pb-2.5">
                                        <Network className="h-4 w-4 text-primary" />
                                        <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                                            Networking & Ports
                                        </h3>
                                    </div>
                                    <div>
                                        {selectedService.ports && selectedService.ports.length > 0 ? (
                                            <div className="space-y-2">
                                                <p className="text-xs text-muted-foreground">Port Bindings (Host : Container):</p>
                                                <div className="flex flex-wrap gap-1.5">
                                                    {selectedService.ports.map((p, idx) => (
                                                        <span
                                                            key={idx}
                                                            className="rounded-md border border-border bg-muted/80 px-2.5 py-1 font-mono text-xs font-medium text-foreground"
                                                        >
                                                            {p}
                                                        </span>
                                                    ))}
                                                </div>
                                            </div>
                                        ) : (
                                            <p className="text-xs text-muted-foreground">
                                                No public port mappings configured for this service.
                                            </p>
                                        )}
                                    </div>
                                </div>

                                {/* Filesystem & Locations */}
                                <div className="space-y-3 rounded-lg border border-border bg-card p-4 md:col-span-2">
                                    <div className="flex items-center gap-2 border-b border-border pb-2.5">
                                        <Folder className="h-4 w-4 text-primary" />
                                        <h3 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                                            Filesystem & Storage
                                        </h3>
                                    </div>
                                    <div className="grid gap-3 sm:grid-cols-2 text-xs">
                                        <div className="rounded border border-border/80 bg-muted/30 p-3">
                                            <span className="text-[11px] font-medium text-muted-foreground">Service Directory</span>
                                            <code className="mt-1 block font-mono text-xs text-primary break-all">
                                                {selectedServiceDir}
                                            </code>
                                        </div>
                                        <div className="rounded border border-border/80 bg-muted/30 p-3">
                                            <span className="text-[11px] font-medium text-muted-foreground">Definition File</span>
                                            <code className="mt-1 block font-mono text-xs text-primary break-all">
                                                {selectedService.runtime === "compose"
                                                    ? `${selectedServiceDir}/docker-compose.yml`
                                                    : `${selectedServiceDir}/Dockerfile`}
                                            </code>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    ) : (
                        /* Empty state when no service is available */
                        <div className="flex flex-1 flex-col items-center justify-center p-12 text-center">
                            <Box className="mb-3 h-12 w-12 text-muted-foreground/40" />
                            <h3 className="text-base font-semibold text-foreground">No Docker services found</h3>
                            <p className="mt-1 max-w-sm text-xs text-muted-foreground">
                                Place service folders under <code className="font-mono text-foreground">{baseDir}</code> or create a new Docker service.
                            </p>
                            <Button
                                size="sm"
                                className="mt-4 gap-2 text-xs"
                                onClick={() => {
                                    setCreateError("");
                                    setCreateModalOpen(true);
                                }}
                            >
                                <Plus className="h-3.5 w-3.5" />
                                Create Service
                            </Button>
                        </div>
                    )}
                </main>
            </div>

            {/* Create Service Modal */}
            {createModalOpen && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4">
                    <div className="relative w-full max-w-lg rounded-xl border border-border bg-card p-6 shadow-2xl space-y-4 max-h-[90vh] overflow-y-auto">
                        <div className="flex items-center justify-between border-b border-border pb-3">
                            <div className="flex items-center gap-2">
                                <Box className="h-5 w-5 text-primary" />
                                <div>
                                    <h3 className="text-sm font-semibold text-foreground">Create Docker Service</h3>
                                    <p className="text-[11px] text-muted-foreground">Runs via Docker under {baseDir}</p>
                                </div>
                            </div>
                            <Button
                                variant="ghost"
                                size="icon"
                                className="h-7 w-7 text-muted-foreground"
                                onClick={() => setCreateModalOpen(false)}
                            >
                                <X className="h-4 w-4" />
                            </Button>
                        </div>

                        {createError && (
                            <div className="rounded-md border border-destructive/30 bg-destructive/10 p-2.5 text-xs text-destructive">
                                {createError}
                            </div>
                        )}

                        <form onSubmit={handleCreateService} className="space-y-4">
                            <div className="space-y-1">
                                <label className="text-xs font-semibold text-foreground">Service Name *</label>
                                <input
                                    type="text"
                                    value={createName}
                                    onChange={(e) => setCreateName(e.target.value)}
                                    placeholder="e.g. redis or my-service"
                                    required
                                    className="h-8 w-full rounded border border-input bg-background px-3 font-mono text-xs outline-none focus:border-primary"
                                />
                                <p className="text-[11px] text-muted-foreground">
                                    Scaffolds to <code className="font-mono">{baseDir}/{createName.trim() || "<name>"}</code>
                                </p>
                            </div>

                            <div className="space-y-1">
                                <label className="text-xs font-semibold text-foreground">Docker Image *</label>
                                <input
                                    type="text"
                                    value={createImage}
                                    onChange={(e) => setCreateImage(e.target.value)}
                                    placeholder="e.g. redis:7-alpine or nginx:alpine"
                                    required
                                    className="h-8 w-full rounded border border-input bg-background px-3 font-mono text-xs outline-none focus:border-primary"
                                />
                            </div>

                            <div className="space-y-1">
                                <label className="text-xs font-semibold text-foreground">Restart Policy</label>
                                <select
                                    value={createRestartPolicy}
                                    onChange={(e) => setCreateRestartPolicy(e.target.value)}
                                    className="h-8 w-full rounded border border-input bg-background px-2.5 text-xs outline-none focus:border-primary"
                                >
                                    <option value="unless-stopped">Unless Stopped</option>
                                    <option value="always">Always (Recommended)</option>
                                    <option value="on-failure">On Failure</option>
                                    <option value="no">No</option>
                                </select>
                            </div>

                            <div className="space-y-1">
                                <label className="text-xs font-semibold text-foreground">Command / Entrypoint (Optional)</label>
                                <input
                                    type="text"
                                    value={createCommand}
                                    onChange={(e) => setCreateCommand(e.target.value)}
                                    placeholder="e.g. redis-server --appendonly yes"
                                    className="h-8 w-full rounded border border-input bg-background px-3 font-mono text-xs outline-none focus:border-primary"
                                />
                            </div>

                            {/* Ports */}
                            <div className="space-y-2 border-t border-border pt-3">
                                <div className="flex items-center justify-between">
                                    <label className="text-xs font-semibold text-foreground">Port Mappings</label>
                                    <button
                                        type="button"
                                        onClick={() => setCreatePorts([...createPorts, { host: "", container: "" }])}
                                        className="text-xs text-primary hover:underline"
                                    >
                                        + Add Port
                                    </button>
                                </div>
                                {createPorts.map((p, idx) => (
                                    <div key={idx} className="flex items-center gap-2">
                                        <input
                                            type="text"
                                            value={p.host}
                                            onChange={(e) => {
                                                const next = [...createPorts];
                                                next[idx] = { ...next[idx], host: e.target.value };
                                                setCreatePorts(next);
                                            }}
                                            placeholder="Host Port (e.g. 6379)"
                                            className="h-8 flex-1 rounded border border-input bg-background px-2.5 font-mono text-xs outline-none focus:border-primary"
                                        />
                                        <span className="text-muted-foreground">:</span>
                                        <input
                                            type="text"
                                            value={p.container}
                                            onChange={(e) => {
                                                const next = [...createPorts];
                                                next[idx] = { ...next[idx], container: e.target.value };
                                                setCreatePorts(next);
                                            }}
                                            placeholder="Container Port (e.g. 6379)"
                                            className="h-8 flex-1 rounded border border-input bg-background px-2.5 font-mono text-xs outline-none focus:border-primary"
                                        />
                                        <Button
                                            type="button"
                                            size="icon"
                                            variant="ghost"
                                            className="h-8 w-8 text-muted-foreground hover:text-destructive"
                                            onClick={() => setCreatePorts(createPorts.filter((_, i) => i !== idx))}
                                        >
                                            <Trash2 className="h-3.5 w-3.5" />
                                        </Button>
                                    </div>
                                ))}
                            </div>

                            {/* Volumes */}
                            <div className="space-y-2 border-t border-border pt-3">
                                <div className="flex items-center justify-between">
                                    <label className="text-xs font-semibold text-foreground">Volume Mounts</label>
                                    <button
                                        type="button"
                                        onClick={() => setCreateVolumes([...createVolumes, { host: "", container: "" }])}
                                        className="text-xs text-primary hover:underline"
                                    >
                                        + Add Volume
                                    </button>
                                </div>
                                {createVolumes.map((v, idx) => (
                                    <div key={idx} className="flex items-center gap-2">
                                        <input
                                            type="text"
                                            value={v.host}
                                            onChange={(e) => {
                                                const next = [...createVolumes];
                                                next[idx] = { ...next[idx], host: e.target.value };
                                                setCreateVolumes(next);
                                            }}
                                            placeholder={`Host Path (${baseDir}/...)`}
                                            className="h-8 flex-1 rounded border border-input bg-background px-2.5 font-mono text-xs outline-none focus:border-primary"
                                        />
                                        <span className="text-muted-foreground">:</span>
                                        <input
                                            type="text"
                                            value={v.container}
                                            onChange={(e) => {
                                                const next = [...createVolumes];
                                                next[idx] = { ...next[idx], container: e.target.value };
                                                setCreateVolumes(next);
                                            }}
                                            placeholder="Container Path (/data)"
                                            className="h-8 flex-1 rounded border border-input bg-background px-2.5 font-mono text-xs outline-none focus:border-primary"
                                        />
                                        <Button
                                            type="button"
                                            size="icon"
                                            variant="ghost"
                                            className="h-8 w-8 text-muted-foreground hover:text-destructive"
                                            onClick={() => setCreateVolumes(createVolumes.filter((_, i) => i !== idx))}
                                        >
                                            <Trash2 className="h-3.5 w-3.5" />
                                        </Button>
                                    </div>
                                ))}
                            </div>

                            {/* Env */}
                            <div className="space-y-2 border-t border-border pt-3">
                                <div className="flex items-center justify-between">
                                    <label className="text-xs font-semibold text-foreground">Environment Variables</label>
                                    <button
                                        type="button"
                                        onClick={() => setCreateEnv([...createEnv, { key: "", value: "" }])}
                                        className="text-xs text-primary hover:underline"
                                    >
                                        + Add Env
                                    </button>
                                </div>
                                {createEnv.map((envItem, idx) => (
                                    <div key={idx} className="flex items-center gap-2">
                                        <input
                                            type="text"
                                            value={envItem.key}
                                            onChange={(e) => {
                                                const next = [...createEnv];
                                                next[idx] = { ...next[idx], key: e.target.value };
                                                setCreateEnv(next);
                                            }}
                                            placeholder="KEY"
                                            className="h-8 flex-1 rounded border border-input bg-background px-2.5 font-mono text-xs outline-none focus:border-primary"
                                        />
                                        <span className="text-muted-foreground">=</span>
                                        <input
                                            type="text"
                                            value={envItem.value}
                                            onChange={(e) => {
                                                const next = [...createEnv];
                                                next[idx] = { ...next[idx], value: e.target.value };
                                                setCreateEnv(next);
                                            }}
                                            placeholder="VALUE"
                                            className="h-8 flex-1 rounded border border-input bg-background px-2.5 font-mono text-xs outline-none focus:border-primary"
                                        />
                                        <Button
                                            type="button"
                                            size="icon"
                                            variant="ghost"
                                            className="h-8 w-8 text-muted-foreground hover:text-destructive"
                                            onClick={() => setCreateEnv(createEnv.filter((_, i) => i !== idx))}
                                        >
                                            <Trash2 className="h-3.5 w-3.5" />
                                        </Button>
                                    </div>
                                ))}
                            </div>

                            <div className="flex items-center justify-end gap-2 border-t border-border pt-4">
                                <Button
                                    type="button"
                                    variant="outline"
                                    size="sm"
                                    onClick={() => setCreateModalOpen(false)}
                                    disabled={createLoading}
                                >
                                    Cancel
                                </Button>
                                <Button type="submit" size="sm" disabled={createLoading} className="gap-2">
                                    {createLoading && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                                    Create Service
                                </Button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {/* Logs Modal */}
            {logsModal && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4">
                    <div className="relative flex max-h-[90vh] w-full max-w-3xl flex-col space-y-4 rounded-xl border border-border bg-card p-6 shadow-2xl">
                        <div className="flex shrink-0 items-center justify-between border-b border-border pb-3">
                            <div className="flex items-center gap-2">
                                <Terminal className="h-5 w-5 text-primary" />
                                <div>
                                    <h3 className="text-sm font-semibold text-foreground">
                                        Logs: {logsModal.name || logsModal.id}
                                    </h3>
                                    <p className="text-[11px] text-muted-foreground">Engine: Docker</p>
                                </div>
                            </div>
                            <div className="flex items-center gap-2">
                                <Button
                                    variant="outline"
                                    size="sm"
                                    className="h-7 gap-1.5 px-2.5 text-xs"
                                    disabled={logsLoading || !logsContent}
                                    onClick={async () => {
                                        if (!logsContent) return;
                                        try {
                                            if (navigator.clipboard?.writeText) {
                                                await navigator.clipboard.writeText(logsContent);
                                            } else {
                                                const textarea = document.createElement("textarea");
                                                textarea.value = logsContent;
                                                textarea.style.position = "fixed";
                                                textarea.style.opacity = "0";
                                                document.body.appendChild(textarea);
                                                textarea.select();
                                                document.execCommand("copy");
                                                document.body.removeChild(textarea);
                                            }
                                            setLogsCopied(true);
                                            window.setTimeout(() => setLogsCopied(false), 2000);
                                        } catch {
                                            // Ignore clipboard errors
                                        }
                                    }}
                                    title="Copy logs"
                                >
                                    {logsCopied ? (
                                        <>
                                            <Check className="h-3.5 w-3.5 text-emerald-500" />
                                            <span>Copied</span>
                                        </>
                                    ) : (
                                        <>
                                            <Copy className="h-3.5 w-3.5" />
                                            <span>Copy</span>
                                        </>
                                    )}
                                </Button>
                                <Button
                                    variant="outline"
                                    size="icon"
                                    className="h-7 w-7"
                                    onClick={() => handleOpenLogs(logsModal)}
                                    disabled={logsLoading}
                                    title="Refresh logs"
                                >
                                    <RefreshCw className={`h-3.5 w-3.5 ${logsLoading ? "animate-spin" : ""}`} />
                                </Button>
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    className="h-7 w-7 text-muted-foreground"
                                    onClick={() => setLogsModal(null)}
                                >
                                    <X className="h-4 w-4" />
                                </Button>
                            </div>
                        </div>

                        <div className="flex-1 overflow-auto rounded-md bg-zinc-950 p-4 font-mono text-xs whitespace-pre-wrap text-zinc-100">
                            {logsLoading ? (
                                <div className="flex items-center justify-center py-10 text-muted-foreground">
                                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                                    Loading logs...
                                </div>
                            ) : (
                                logsContent || "No logs available."
                            )}
                        </div>
                    </div>
                </div>
            )}

            {/* Dockerfile / Compose Modal */}
            {dockerfileModal && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4">
                    <div className="relative flex max-h-[90vh] w-full max-w-2xl flex-col space-y-4 rounded-xl border border-border bg-card p-6 shadow-2xl">
                        <div className="flex shrink-0 items-center justify-between border-b border-border pb-3">
                            <div className="flex items-center gap-2">
                                <FileCode2 className="h-5 w-5 text-primary" />
                                <div>
                                    <h3 className="text-sm font-semibold text-foreground">
                                        {dockerfilePath.endsWith(".yml") || dockerfilePath.endsWith(".yaml")
                                            ? `Compose: ${dockerfileModal.name}`
                                            : `Dockerfile: ${dockerfileModal.name}`}
                                    </h3>
                                    <p className="text-[11px] font-mono text-muted-foreground">
                                        {dockerfilePath}
                                    </p>
                                </div>
                            </div>
                            <Button
                                variant="ghost"
                                size="icon"
                                className="h-7 w-7 text-muted-foreground"
                                onClick={() => setDockerfileModal(null)}
                            >
                                <X className="h-4 w-4" />
                            </Button>
                        </div>

                        {dockerfileError && (
                            <div className="rounded-md border border-destructive/30 bg-destructive/10 p-2.5 text-xs text-destructive">
                                {dockerfileError}
                            </div>
                        )}

                        <div className="flex flex-1 flex-col">
                            {dockerfileLoading ? (
                                <div className="flex items-center justify-center py-10 text-muted-foreground">
                                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                                    Loading file...
                                </div>
                            ) : (
                                <textarea
                                    value={dockerfileContent}
                                    onChange={(e) => setDockerfileContent(e.target.value)}
                                    placeholder="# Dockerfile or Compose contents..."
                                    rows={14}
                                    className="w-full flex-1 resize-none rounded border border-border bg-zinc-950 p-3 font-mono text-xs text-zinc-100 outline-none focus:border-primary"
                                />
                            )}
                        </div>

                        <div className="flex shrink-0 items-center justify-end gap-2 border-t border-border pt-3">
                            <Button
                                variant="outline"
                                size="sm"
                                onClick={() => setDockerfileModal(null)}
                                disabled={dockerfileSaving}
                            >
                                Cancel
                            </Button>
                            <Button
                                size="sm"
                                onClick={handleSaveDockerfile}
                                disabled={dockerfileSaving || dockerfileLoading}
                                className="gap-2"
                            >
                                {dockerfileSaving && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                                Save File
                            </Button>
                        </div>
                    </div>
                </div>
            )}

            {/* Delete Modal */}
            {deleteModal && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-xs p-4">
                    <div className="relative w-full max-w-md space-y-4 rounded-xl border border-border bg-card p-6 shadow-2xl">
                        <div className="flex items-center gap-2.5 text-destructive">
                            <AlertCircle className="h-5 w-5" />
                            <h3 className="text-sm font-semibold">Delete Service</h3>
                        </div>
                        <p className="text-xs text-muted-foreground">
                            Are you sure you want to delete service{" "}
                            <span className="font-mono font-semibold text-foreground">
                                {deleteModal.name || deleteModal.id}
                            </span>
                            ? This will stop and remove the Docker container and delete its directory{" "}
                            <span className="font-mono text-foreground">
                                {deleteModal.path || `${baseDir}/${deleteModal.name}`}
                            </span>.
                        </p>
                        <div className="flex items-center justify-end gap-2 border-t border-border pt-4">
                            <Button
                                variant="outline"
                                size="sm"
                                onClick={() => setDeleteModal(null)}
                                disabled={deleteLoading}
                            >
                                Cancel
                            </Button>
                            <Button
                                variant="destructive"
                                size="sm"
                                onClick={handleDeleteService}
                                disabled={deleteLoading}
                                className="gap-2"
                            >
                                {deleteLoading && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                                Delete Service
                            </Button>
                        </div>
                    </div>
                </div>
            )}
        </DashboardLayout>
    );
}
