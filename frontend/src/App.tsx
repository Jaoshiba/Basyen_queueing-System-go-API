import { useEffect, useState, type FormEvent } from "react";
import TeamPanel from "./Team";

type View = { court: string[]; newQueue: string[]; oldQueue: string[]; champ: string; checkedIn: string[];
  secondsLeft: Record<string, number>; votes: Record<string, number>; votesNeeded: number };

export default function App() {
  const [view, setView] = useState<View>();
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [voter, setVoter] = useState("");

  async function load() {
    try {
      const res = await fetch("/api/court");
      if (!res.ok) throw new Error();
      setView(await res.json());
    } catch {
      setError("เชื่อมต่อ server ไม่ได้");
    }
  }

  // Polling for now; SSE replaces it later.
  useEffect(() => {
    load();
    const t = setInterval(load, 1000);
    return () => clearInterval(t);
  }, []);

  async function send(path: string, team: string) {
    const res = await fetch(`/api/${path}`, { method: "POST", body: JSON.stringify({ name: team, voter }) });
    setError(res.ok ? "" : await res.text());
    await load();
    return res.ok;
  }

  async function join(e: FormEvent) {
    e.preventDefault();
    if (await send("queue", name)) setName("");
  }

  const court = view?.court ?? [];
  const canReport = court.length === 2 && view?.checkedIn.length === 2;

  const teams = view
    ? [...view.court, ...view.newQueue, ...view.oldQueue, view.champ].filter(Boolean)
    : [];

  return (
    <main>
      <h1>Basyen Queue</h1>
      <TeamPanel />
      <hr />
      <form onSubmit={join}>
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="ชื่อทีม" />
        <button disabled={!name.trim()}>เข้าคิว</button>
      </form>
      {error && <p role="alert">{error}</p>}
      <h2>ในสนาม: {court.join(" vs ") || "ว่าง"}</h2>
      <label>
        โหวตในนามทีม{" "}
        <select value={voter} onChange={(e) => setVoter(e.target.value)}>
          <option value="">- เลือก -</option>
          {teams.map((t) => <option key={t}>{t}</option>)}
        </select>
      </label>
      {court.map((team) => (
        <p key={team}>
          {team}{" "}
          {view?.checkedIn.includes(team) ? (
            "✅ มาแล้ว "
          ) : (
            <button onClick={() => send("checkin", team)}>Check-in</button>
          )}
          {view && view.secondsLeft[team] > 0 && `เหลือ ${view.secondsLeft[team]} วินาที `}
          {view && view.secondsLeft[team] === 0 && (
            <button disabled={!voter || voter === team} onClick={() => send("skip", team)}>
              vote ข้าม ({view.votes[team]}/{view.votesNeeded})
            </button>
          )}
          {canReport && <button onClick={() => send("result", team)}>เราแพ้</button>}
        </p>
      ))}
      <p>แชมป์พัก: {view?.champ || "-"}</p>
      <p>New: {view?.newQueue.join(", ") || "-"}</p>
      <p>Old: {view?.oldQueue.join(", ") || "-"}</p>
    </main>
  );
}
