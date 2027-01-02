import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import {
  Activity,
  ArrowDownUp,
  Download,
  Gauge,
  Globe2,
  ArrowDown,
  ArrowUp,
  Terminal,
  Trash2,
  PlugZap,
  RefreshCw,
  Search,
  Settings,
  ShieldCheck,
  WifiOff,
  Zap,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  Connect,
  Disconnect,
  GetConnectionStatus,
  GetPreferences,
  RefreshServers,
  SetMinimizeOnClose,
} from "../bindings/github.com/shigure-ruiseki/umajpvpn/internal/app/service";
import { CheckForUpdates, GetVersion } from "../bindings/github.com/shigure-ruiseki/umajpvpn/internal/app/updateservice";

type Server = {
  hostName: string;
  ip: string;
  ping: number;
  speed: number;
  countryLong: string;
  countryShort: string;
  sessions: number;
  operator: string;
  favorite: boolean;
};
type Status = { state: string; server?: string; ip?: string; error?: string };
type SortKey = "ping" | "speed" | "sessions";
type LogEntry = { id: number; time: string; level: "info" | "success" | "error"; message: string };

function App() {
  const [servers, setServers] = useState<Server[]>([]);
  const [status, setStatus] = useState<Status>({ state: "disconnected" });
  const [query, setQuery] = useState("");
  const [sortKey, setSortKey] = useState<SortKey>("speed");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [consoleOpen, setConsoleOpen] = useState(false);
  const [autoConnecting, setAutoConnecting] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [version, setVersion] = useState("...");
  const [checkingUpdates, setCheckingUpdates] = useState(false);
  const [updateMessage, setUpdateMessage] = useState("");
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [minimizeOnClose, setMinimizeOnCloseState] = useState(true);
  const quickConnectCancelRef = useRef<(() => void) | null>(null);
  const windowMinimizedRef = useRef(false);
  const pendingLogsRef = useRef<LogEntry[]>([]);
  const latestStatusRef = useRef<Status | null>(null);

  const refresh = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const [nextServers, nextStatus] = await Promise.all([
        RefreshServers(),
        GetConnectionStatus(),
      ]);
      setServers(nextServers);
      setStatus(nextStatus);
      appendLog("success", `Loaded ${nextServers.length} Japan relays`);
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : String(cause);
      setError(message);
      appendLog("error", `Server refresh failed · ${message}`);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
    void GetVersion().then(setVersion).catch(() => setVersion("unknown"));
    void GetPreferences()
      .then((preferences) => setMinimizeOnCloseState(preferences.minimizeOnClose))
      .catch((cause) => setError(cause instanceof Error ? cause.message : String(cause)));
    const offLog = Events.On("vpn:log", (event) => {
      const entry = event.data as { level?: LogEntry["level"]; message?: string };
      if (entry.message) appendLog(entry.level === "error" || entry.level === "success" ? entry.level : "info", entry.message);
    });
    const off = Events.On("vpn:status", (event) => {
      const next = event.data as Status;
      if (windowMinimizedRef.current) {
        latestStatusRef.current = next;
        return;
      }
      setStatus(next);
      appendLog(next.state === "error" ? "error" : next.state === "connected" ? "success" : "info", statusMessage(next));
    });
    const applyWindowVisibility = (minimized: boolean) => {
      if (windowMinimizedRef.current === minimized) return;
      windowMinimizedRef.current = minimized;
      document.documentElement.dataset.windowMinimized = String(minimized);
      if (!minimized) {
        const pending = pendingLogsRef.current;
        pendingLogsRef.current = [];
        if (pending.length > 0) setLogs((current) => [...current, ...pending].slice(-300));
        if (latestStatusRef.current) {
          const latestStatus = latestStatusRef.current;
          latestStatusRef.current = null;
          setStatus(latestStatus);
          appendLog(latestStatus.state === "error" ? "error" : latestStatus.state === "connected" ? "success" : "info", statusMessage(latestStatus));
        }
      }
    };
    const offWindowState = Events.On("app:window-state", (event) => {
      applyWindowVisibility(Boolean(event.data));
    });
    const onVisibilityChange = () => {
      applyWindowVisibility(document.visibilityState === "hidden");
    };
    document.addEventListener("visibilitychange", onVisibilityChange);
    onVisibilityChange();
    return () => {
      offWindowState();
      document.removeEventListener("visibilitychange", onVisibilityChange);
      off();
      offLog();
      delete document.documentElement.dataset.windowMinimized;
    };
  }, [refresh]);

  const visibleServers = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return servers
      .filter((server) =>
        !needle || [server.hostName, server.ip, server.operator].some((value) => value.toLowerCase().includes(needle)),
      )
      .sort((a, b) => (a[sortKey] - b[sortKey]) * (sortDirection === "asc" ? 1 : -1));
  }, [servers, query, sortKey, sortDirection]);

  function appendLog(level: LogEntry["level"], message: string) {
    const entry: LogEntry = {
      id: Date.now() + Math.random(),
      time: new Date().toLocaleTimeString("en-GB", { hour12: false }),
      level,
      message,
    };
    if (windowMinimizedRef.current) {
      pendingLogsRef.current.push(entry);
      if (pendingLogsRef.current.length > 300) pendingLogsRef.current.splice(0, pendingLogsRef.current.length - 300);
      return;
    }
    setLogs((current) => [...current, entry].slice(-300));
  }

  function statusMessage(next: Status) {
    switch (next.state) {
      case "connecting": return `Connecting to ${next.server ?? "server"}…`;
      case "connected": return `Tunnel established · ${next.server ?? "server"}${next.ip ? ` · ${next.ip}` : ""}`;
      case "disconnecting": return "Disconnecting VPN tunnel…";
      case "disconnected": return "VPN tunnel disconnected";
      case "error": return next.error || "VPN connection failed";
      default: return `VPN state: ${next.state}`;
    }
  }

  function changeSort(key: SortKey) {
    if (sortKey === key) setSortDirection((direction) => direction === "asc" ? "desc" : "asc");
    else { setSortKey(key); setSortDirection(key === "ping" ? "asc" : "desc"); }
  }

  function SortHeading({ label, sort }: { label: string; sort: SortKey }) {
    const active = sortKey === sort;
    return <button className={`inline-flex items-center gap-1.5 transition-colors hover:text-foreground ${active ? "text-foreground" : ""}`} onClick={() => changeSort(sort)}>{label}{active ? sortDirection === "asc" ? <ArrowUp className="size-3" /> : <ArrowDown className="size-3" /> : <ArrowDownUp className="size-3 opacity-40" />}</button>;
  }

  function stopQuickConnect() {
    if (quickConnectCancelRef.current) {
      quickConnectCancelRef.current();
      quickConnectCancelRef.current = null;
    }
  }

  function waitForConnectionResult(ip: string): { promise: Promise<void>; cancel: () => void } {
    let cancelFn = () => {};
    const promise = new Promise<void>((resolve, reject) => {
      let settled = false;
      let off = () => {};
      const finish = (error?: Error) => {
        if (settled) return;
        settled = true;
        off();
        clearTimeout(timeout);
        error ? reject(error) : resolve();
      };
      cancelFn = () => finish(new Error("QUICK_CONNECT_CANCELLED"));
      const timeout = window.setTimeout(() => finish(new Error("Connection attempt timed out")), 35_000);
      off = Events.On("vpn:status", (event) => {
        const next = event.data as Status;
        if (next.state === "connected" && next.ip) finish();
        else if (next.state === "error") finish(new Error(next.error || `Could not connect to ${ip}`));
      });
    });
    return { promise, cancel: cancelFn };
  }

  async function connectServer(ip: string) {
    if (autoConnecting) {
      stopQuickConnect();
      appendLog("info", "Quick connect cancelled · switching to selected server");
    }
    const server = servers.find((item) => item.ip === ip);
    setError("");
    appendLog("info", `Connect requested · ${server?.hostName ?? ip} (${ip})`);
    try {
      await Connect(ip);
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : String(cause);
      setError(message);
      appendLog("error", `Connect failed · ${ip} · ${message}`);
    }
  }

  async function quickConnect() {
    if (autoConnecting || busy || connected) return;
    const candidates = visibleServers;
    if (candidates.length === 0) return;

    let cancelled = false;
    let cancelCurrentWait = () => {};
    quickConnectCancelRef.current = () => {
      cancelled = true;
      cancelCurrentWait();
    };

    setAutoConnecting(true);
    setError("");
    appendLog("info", `Auto connect started · trying ${candidates.length} Japan VPN servers`);
    try {
      for (let index = 0; index < candidates.length; index++) {
        if (cancelled) return;
        const server = candidates[index];
        appendLog("info", `Attempt ${index + 1}/${candidates.length} · ${server.hostName} (${server.ip})`);
        const wait = waitForConnectionResult(server.ip);
        cancelCurrentWait = wait.cancel;
        try {
          await Connect(server.ip);
          await wait.promise;
          if (cancelled) return;
          appendLog("success", `Connected · ${server.hostName}`);
          return;
        } catch (cause) {
          if (cancelled || (cause instanceof Error && cause.message === "QUICK_CONNECT_CANCELLED")) {
            return;
          }
          const message = cause instanceof Error ? cause.message : String(cause);
          appendLog("error", `Failed · ${server.hostName} · ${message}`);
          await Disconnect().catch(() => undefined);
          if (index === candidates.length - 1) setError(`Unable to connect to any of the ${candidates.length} available servers.`);
        }
      }
    } finally {
      quickConnectCancelRef.current = null;
      setAutoConnecting(false);
    }
  }

  async function disconnect() {
    stopQuickConnect();
    try {
      appendLog("info", "Disconnect requested");
      await Disconnect();
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : String(cause);
      setError(message);
      appendLog("error", `Disconnect failed · ${message}`);
    }
  }

  async function updateMinimizeOnClose(enabled: boolean) {
    const previous = minimizeOnClose;
    setMinimizeOnCloseState(enabled);
    try {
      await SetMinimizeOnClose(enabled);
    } catch (cause) {
      setMinimizeOnCloseState(previous);
      setError(cause instanceof Error ? cause.message : String(cause));
    }
  }

  async function checkForUpdates() {
    setCheckingUpdates(true);
    setUpdateMessage("");
    try {
      setUpdateMessage(await CheckForUpdates());
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setCheckingUpdates(false);
    }
  }

  const connected = status.state === "connected";
  const busy = ["connecting", "disconnecting"].includes(status.state);

  return (
    <main className="dark h-dvh overflow-hidden bg-background text-foreground">
      <div className="mx-auto flex h-full min-h-0 w-full max-w-[1440px] flex-col overflow-hidden px-5 py-5 sm:px-8 lg:px-12">
        {settingsOpen && (
          <div className="fixed inset-0 z-50 grid place-items-center bg-black/60 p-4" onMouseDown={(event) => {
            if (event.target === event.currentTarget) setSettingsOpen(false);
          }}>
            <section role="dialog" aria-modal="true" aria-labelledby="settings-title" className="w-full max-w-md rounded-xl border border-border bg-card p-6 shadow-2xl">
              <div className="flex items-start justify-between gap-4">
                <div>
                  <h2 id="settings-title" className="text-lg font-semibold">Settings</h2>
                  <p className="mt-1 text-sm text-muted-foreground">Application behavior</p>
                </div>
                <Button variant="ghost" size="sm" onClick={() => setSettingsOpen(false)}>Close</Button>
              </div>
              <div className="mt-6 flex items-center justify-between gap-4">
                <div className="min-w-0">
                  <div className="text-sm font-medium">Minimize to tray on close</div>
                  <p className="mt-1 text-xs text-muted-foreground">Keep UmaJPVPN and the VPN connection running when you close this window. Use Quit from the tray menu to exit completely.</p>
                </div>
                <button
                  type="button"
                  role="switch"
                  aria-checked={minimizeOnClose}
                  aria-label="Minimize to tray on close"
                  onClick={() => void updateMinimizeOnClose(!minimizeOnClose)}
                  className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors ${minimizeOnClose ? "bg-primary" : "bg-muted"}`}
                >
                  <span className={`inline-block size-4 rounded-full bg-white transition-transform ${minimizeOnClose ? "translate-x-6" : "translate-x-1"}`} />
                </button>
              </div>
            </section>
          </div>
        )}
        <header className="flex shrink-0 flex-wrap items-center justify-between gap-4 border-b border-border/70 pb-5">
          <div className="flex items-center gap-3">
            <div className="grid size-10 place-items-center rounded-xl bg-primary text-primary-foreground shadow-sm">
              <ShieldCheck className="size-5" />
            </div>
            <div>
              <div className="text-sm font-semibold tracking-tight">UmaJPVPN</div>
              <div className="text-xs text-muted-foreground">Japan relay manager</div>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <Badge variant="outline" className="hidden h-8 gap-2 border-emerald-900/70 bg-emerald-950/40 px-3 text-emerald-400 sm:inline-flex">
              <span className="size-1.5 rounded-full bg-emerald-400" /> Engine ready
            </Badge>
            <Button variant="outline" size="icon" onClick={() => setSettingsOpen(true)} aria-label="Settings" title="Settings">
              <Settings />
            </Button>
            <Button variant="outline" size="sm" onClick={() => void checkForUpdates()} disabled={checkingUpdates}>
              <Download className={checkingUpdates ? "animate-spin" : ""} />
              {checkingUpdates ? "Checking…" : "Check updates"}
            </Button>
            <Button variant="outline" size="icon" onClick={() => void refresh()} disabled={loading} aria-label="Refresh servers">
              <RefreshCw className={loading ? "animate-spin" : ""} />
            </Button>
          </div>
        </header>

        <section className="flex shrink-0 flex-wrap items-end justify-between gap-3 py-5">
          <div>
            <div className="text-xs font-medium uppercase tracking-[0.18em] text-muted-foreground">Connection · v{version}</div>
            <h1 className="mt-1 text-3xl font-semibold tracking-tight">VPN Gate</h1>
          </div>
          <Badge variant="secondary" className="gap-1.5 px-3 py-1 text-xs text-muted-foreground">
            <Globe2 /> Japan VPN relay network
          </Badge>
        </section>

        <Card className={`mb-5 shrink-0 overflow-hidden ${connected ? "border-emerald-900/70 bg-emerald-950/20" : "bg-card"}`}>
          <CardContent className="flex flex-wrap items-center gap-4 p-5 sm:p-6">
            <div className={`grid size-12 shrink-0 place-items-center rounded-xl ${connected ? "bg-emerald-900/50 text-emerald-300" : "bg-muted text-foreground"}`}>
              {connected ? <ShieldCheck className="size-6" /> : <PlugZap className="size-6" />}
            </div>
            <div className="min-w-0 flex-1 space-y-1">
              <div className="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">Tunnel status</div>
              <div className="font-semibold">
                {connected ? "Protected connection" : status.state === "connecting" ? "Connecting…" : status.state === "disconnecting" ? "Disconnecting…" : status.state === "error" ? "Connection failed" : "Not connected"}
              </div>
              <p className="text-xs text-muted-foreground">
                {status.server ? `${status.server}${status.ip ? ` · ${status.ip}` : ""}` : "Only Uma Musume JP API traffic is routed through the VPN."}
              </p>
            </div>
            {connected ? (
              <Button variant="destructive" size="sm" className="ml-auto" onClick={() => void disconnect()}>
                <WifiOff /> Disconnect
              </Button>
            ) : (
              <Badge variant="outline" className="ml-auto gap-1.5 border-emerald-900/70 text-emerald-400">
                <ShieldCheck /> Split tunneling
              </Badge>
            )}
          </CardContent>
        </Card>

        {error && <div role="alert" className="mb-4 rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive">{error}</div>}
        {status.error && <div role="alert" className="mb-4 rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive">{status.error}</div>}
        {updateMessage && <div role="status" className="mb-4 rounded-lg border border-emerald-900/70 bg-emerald-950/30 px-4 py-3 text-sm text-emerald-300">{updateMessage}</div>}

        <section className="flex min-h-0 flex-1 flex-col gap-4">
          <div className="flex flex-col justify-between gap-4 xl:flex-row xl:items-end">
            <div>
              <div className="text-[10px] font-semibold uppercase tracking-[0.18em] text-muted-foreground">VPN Gate · Japan</div>
              <h2 className="mt-1 flex items-center gap-2 text-xl font-semibold tracking-tight">
                Available servers
                <Badge variant="secondary" className="tabular-nums">{visibleServers.length}</Badge>
              </h2>
            </div>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
              <div className="relative min-w-0 flex-1 sm:w-64 sm:flex-none">
                <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
                <Input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search host, IP, operator…" className="h-9 pl-9" />
              </div>
              <Button size="sm" onClick={() => void quickConnect()} disabled={loading || busy || connected || autoConnecting || visibleServers.length === 0}>
                <Zap /> {autoConnecting ? "Trying servers…" : "Quick connect"}
              </Button>
              <Button variant="outline" size="sm" onClick={() => void refresh()} disabled={loading}>
                <ArrowDownUp /> Refresh
              </Button>
            </div>
          </div>

          <Card className="flex min-h-0 flex-1 flex-col overflow-hidden py-0">
            <div className="server-list-scroll min-h-0 flex-1 overflow-auto">
              <Table>
                <TableHeader>
                  <TableRow className="bg-muted/50 hover:bg-muted/50">
                    <TableHead className="h-11 pl-5 text-[10px] font-semibold uppercase tracking-wider">Server</TableHead>
                    <TableHead className="text-[10px] font-semibold uppercase tracking-wider"><SortHeading label="Latency" sort="ping" /></TableHead>
                    <TableHead className="text-[10px] font-semibold uppercase tracking-wider"><SortHeading label="Speed" sort="speed" /></TableHead>
                    <TableHead className="text-[10px] font-semibold uppercase tracking-wider"><SortHeading label="Sessions" sort="sessions" /></TableHead>
                    <TableHead className="pr-5 text-right text-[10px] font-semibold uppercase tracking-wider">Actions</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {visibleServers.map((server) => (
                    <TableRow key={server.ip} className="group">
                      <TableCell className="py-3 pl-5">
                        <div className="flex min-w-[230px] items-center gap-3">
                          <div className="min-w-0">
                            <div className="truncate text-sm font-medium text-foreground">{server.hostName}</div>
                            <div className="mt-0.5 truncate text-xs text-muted-foreground">{server.ip} · {server.operator || "VPN Gate volunteer"}</div>
                          </div>
                        </div>
                      </TableCell>
                      <TableCell>
                        <Badge variant="outline" className={server.ping < 100 ? "border-emerald-900/70 bg-emerald-950/30 text-emerald-400" : "border-amber-900/70 bg-amber-950/30 text-amber-300"}>
                          <Gauge /> {server.ping} ms
                        </Badge>
                      </TableCell>
                      <TableCell className="text-sm tabular-nums">{server.speed} Mbps</TableCell>
                      <TableCell className="text-sm tabular-nums text-muted-foreground">{server.sessions.toLocaleString()}</TableCell>
                      <TableCell className="pr-5">
                        <div className="flex items-center justify-end gap-2">
                          <Button size="sm" variant="outline" onClick={() => void connectServer(server.ip)}>
                            <PlugZap /> Connect
                          </Button>
                        </div>
                      </TableCell>
                    </TableRow>
                  ))}
                  {visibleServers.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={5} className="h-28 text-center text-sm text-muted-foreground">
                        {loading ? "Loading Japan VPN Gate relays…" : "No servers found. Refresh the list or change your search."}
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </div>
          </Card>
        </section>

        <div className="shrink-0 pt-4">
          {consoleOpen && (
            <section id="vpn-console" className="mb-4 overflow-hidden rounded-xl border border-border bg-[#101113] shadow-inner">
              <div className="flex items-center justify-between border-b border-border bg-[#191a1d] px-4 py-2.5">
                <div className="flex items-center gap-2 text-xs font-medium text-muted-foreground"><Terminal className="size-3.5" /> Console <span className="font-mono text-[10px] text-muted-foreground/60">VPN / EVENTS</span></div>
                <div className="flex items-center gap-2">
                  <span className="font-mono text-[10px] text-muted-foreground">{logs.length} lines</span>
                  <Button variant="ghost" size="icon-xs" title="Clear console" aria-label="Clear console" onClick={() => setLogs([])}><Trash2 /></Button>
                </div>
              </div>
              <div className="h-48 overflow-y-auto select-text px-4 py-3 font-mono text-[11px] leading-5" role="log" aria-live="polite">
                {logs.length === 0 ? <div className="text-muted-foreground/60">Waiting for VPN events…</div> : logs.map((entry) => <div key={entry.id} className="grid cursor-text grid-cols-[8ch_8ch_minmax(0,1fr)] items-start gap-x-3 select-text"><span className="select-text whitespace-nowrap text-muted-foreground/50">{entry.time}</span><span className={`select-text whitespace-nowrap uppercase ${entry.level === "error" ? "text-red-400" : entry.level === "success" ? "text-emerald-400" : "text-sky-400"}`}>{entry.level}</span><span className="min-w-0 break-all select-text text-[#c8cbd0]">{entry.message}</span></div>)}
              </div>
            </section>
          )}
          <Separator className="mb-4" />
          <footer className="flex flex-wrap items-center justify-between gap-3 text-xs text-muted-foreground">
            <span className="inline-flex items-center gap-2"><span className="size-1.5 rounded-full bg-emerald-400" /> {servers.length} Japan relays loaded</span>
            <div className="flex items-center gap-3">
              <span className="inline-flex items-center gap-2"><Activity className="size-3.5" /> API split tunneling enabled</span>
              <Button variant="ghost" size="sm" className="h-7 gap-1.5 px-2 text-xs" aria-expanded={consoleOpen} aria-controls="vpn-console" onClick={() => setConsoleOpen((open) => !open)}>
                <Terminal className="size-3.5" /> Console <span className="font-mono text-[10px] text-muted-foreground">{logs.length}</span>
                {consoleOpen ? <ArrowDown className="size-3" /> : <ArrowUp className="size-3" />}
              </Button>
            </div>
          </footer>
        </div>
      </div>
    </main>
  );
}

export default App;
