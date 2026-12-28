import { useEffect, useState, type FormEvent } from "react";

type View = { court: string[]; newQueue: string[]; oldQueue: string[]; champ: string; checkedIn: string[] };

export default function App() {
  const [view, setView] = useState<View>();
  const [name, setName] = useState("");
  const [error, setError] = useState("");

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
    const t = setInterval(load, 3000);
    return () => clearInterval(t);
  }, []);

  async function send(path: string, team: string) {
    const res = await fetch(`/api/${path}`, { method: "POST", body: JSON.stringify({ name: team }) });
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

  return (
    <main>
      <h1>Basyen Queue</h1>
      <form onSubmit={join}>
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="ชื่อทีม" />
        <button disabled={!name.trim()}>เข้าคิว</button>
      </form>
      {error && <p role="alert">{error}</p>}
      <h2>ในสนาม: {court.join(" vs ") || "ว่าง"}</h2>
      {court.map((team) => (
        <p key={team}>
          {team}{" "}
          {view?.checkedIn.includes(team) ? (
            "✅ มาแล้ว "
          ) : (
            <button onClick={() => send("checkin", team)}>Check-in</button>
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
