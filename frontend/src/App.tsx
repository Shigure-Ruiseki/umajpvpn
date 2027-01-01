import { useCallback, useEffect, useMemo, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Activity, ArrowDownUp, Download, Heart, PlugZap, RefreshCw, ShieldCheck, Wifi, WifiOff } from "lucide-react";

type Server = {
  hostName: string; ip: string; ping: number; speed: number;
  countryLong: string; countryShort: string; sessions: number;
  operator: string; favorite: boolean;
};
type Favorite = { ip: string; hostName: string; alias?: string; savedAt: string };
type Status = { state: string; server?: string; ip?: string; error?: string };

import {
  Connect,
  Disconnect,
  GetConnectionStatus,
  ListFavorites,
  ListServers,
  RefreshServers,
  ToggleFavorite,
} from "../bindings/github.com/shigure-ruiseki/umajpvpn/internal/app/service";
import { CheckForUpdates, GetVersion } from "../bindings/github.com/shigure-ruiseki/umajpvpn/internal/app/updateservice";

function App() {
  const [servers, setServers] = useState<Server[]>([]);
  const [favorites, setFavorites] = useState<Favorite[]>([]);
  const [status, setStatus] = useState<Status>({ state: "disconnected" });
  const [query, setQuery] = useState("");
  const [favoriteOnly, setFavoriteOnly] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [version, setVersion] = useState("...");
  const [checkingUpdates, setCheckingUpdates] = useState(false);
  const [updateMessage, setUpdateMessage] = useState("");

  const refresh = useCallback(async () => {
    setLoading(true); setError("");
    try {
      const [nextServers, nextFavorites, nextStatus] = await Promise.all([
        RefreshServers(), ListFavorites(), GetConnectionStatus(),
      ]);
      setServers(nextServers); setFavorites(nextFavorites); setStatus(nextStatus);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally { setLoading(false); }
  }, []);

  useEffect(() => {
    void refresh();
    void GetVersion().then(setVersion).catch(() => setVersion("unknown"));
    const off = Events.On("vpn:status", (event) => setStatus(event.data as Status));
    return () => off();
  }, [refresh]);

  const visibleServers = useMemo(() => {
    const needle = query.trim().toLowerCase();
    return servers.filter((server) => {
      if (favoriteOnly && !server.favorite) return false;
      return !needle || [server.hostName, server.ip, server.operator].some((value) => value.toLowerCase().includes(needle));
    });
  }, [servers, query, favoriteOnly]);

  async function toggleFavorite(ip: string) {
    try {
      await ToggleFavorite(ip);
      const [nextServers, nextFavorites] = await Promise.all([ListServers(), ListFavorites()]);
      setServers(nextServers); setFavorites(nextFavorites);
    } catch (cause) { setError(cause instanceof Error ? cause.message : String(cause)); }
  }

  async function connect(ip: string) {
    try { setError(""); await Connect(ip); }
    catch (cause) { setError(cause instanceof Error ? cause.message : String(cause)); }
  }

  async function disconnect() {
    try { await Disconnect(); }
    catch (cause) { setError(cause instanceof Error ? cause.message : String(cause)); }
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

  return (
    <main className="shell">
      <aside className="sidebar">
        <div className="brand"><div className="brand-icon"><ShieldCheck size={21}/></div><div><strong>UmaJPVPN</strong><span>Japan relay manager</span></div></div>
        <div className="nav-label">WORKSPACE</div>
        <button className="nav active"><Wifi size={17}/> VPN Gate servers</button>
        <button className="nav" onClick={() => setFavoriteOnly((value) => !value)}><Heart size={17}/> Favorites <span className="count">{favorites.length}</span></button>
        <div className="sidebar-bottom"><span className="status-dot"/><span>VPN engine ready</span><small>OpenVPN</small></div>
      </aside>
      <section className="content">
        <header className="topbar"><div><span className="eyebrow">CONNECTION · v{version}</span><h1>VPN Gate</h1></div><div className="toolbar"><button className="secondary-button" onClick={() => void checkForUpdates()} disabled={checkingUpdates}><Download size={15} className={checkingUpdates ? "spin" : ""}/>{checkingUpdates ? "Checking…" : "Check for updates"}</button><button className="icon-button" onClick={() => void refresh()} disabled={loading} title="Refresh servers"><RefreshCw size={17} className={loading ? "spin" : ""}/></button></div></header>
        <section className={"connection-card " + (status.state === "connected" ? "connected" : "")}>
          <div className="connection-symbol">{status.state === "connected" ? <ShieldCheck size={25}/> : <PlugZap size={25}/>}</div>
          <div className="connection-copy"><span className="eyebrow">TUNNEL STATUS</span><strong>{status.state === "connected" ? "Protected connection" : status.state === "connecting" ? "Connecting…" : status.state === "disconnecting" ? "Disconnecting…" : status.state === "error" ? "Connection failed" : "Not connected"}</strong><span>{status.server ? status.server + (status.ip ? " · " + status.ip : "") : "Only Uma Musume JP API traffic is routed through the VPN."}</span></div>
          {status.state === "connected" ? <button className="danger-button" onClick={() => void disconnect()}><WifiOff size={16}/> Disconnect</button> : <span className="secure-label"><ShieldCheck size={15}/> Split tunneling</span>}
        </section>
        {error && <div className="error-banner">{error}</div>}
        {updateMessage && <div className="update-banner">{updateMessage}</div>}
        {status.error && <div className="error-banner">{status.error}</div>}
        <div className="section-heading"><div><span className="eyebrow">VPN GATE · JAPAN</span><h2>Available servers <span>{visibleServers.length}</span></h2></div><div className="toolbar"><label className="search"><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search host, IP, operator…"/></label><button className="secondary-button" onClick={() => void refresh()} disabled={loading}><ArrowDownUp size={15}/> Refresh</button></div></div>
        <div className="table-wrap"><table><thead><tr><th>SERVER</th><th>LATENCY</th><th>SPEED</th><th>SESSIONS</th><th> </th></tr></thead><tbody>
          {visibleServers.map((server) => <tr key={server.ip}><td><div className="server-name"><span className="flag">JP</span><div><strong>{server.hostName}</strong><small>{server.ip} · {server.operator || "VPN Gate volunteer"}</small></div></div></td><td><span className={server.ping < 100 ? "metric good" : "metric"}>{server.ping} ms</span></td><td><strong>{server.speed} Mbps</strong></td><td>{server.sessions.toLocaleString()}</td><td><div className="row-actions"><button className={"favorite-button " + (server.favorite ? "selected" : "")} title="Toggle favorite" onClick={() => void toggleFavorite(server.ip)}><Heart size={17} fill={server.favorite ? "currentColor" : "none"}/></button><button className="connect-button" disabled={status.state === "connecting" || status.state === "connected" || status.state === "disconnecting"} onClick={() => void connect(server.ip)}>Connect</button></div></td></tr>)}
          {visibleServers.length === 0 && <tr><td colSpan={5} className="empty">{loading ? "Loading Japan VPN Gate relays…" : "No servers found. Refresh the list or change your search."}</td></tr>}
        </tbody></table></div>
        <footer><span><span className="status-dot"/> {servers.length} Japan relays loaded</span><span><Activity size={14}/> API split tunneling enabled</span></footer>
      </section>
    </main>
  );
}
export default App;
