import { useEffect, useState, type FormEvent } from "react";

type View = { court: string[]; newQueue: string[]; oldQueue: string[]; champ: string };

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

  async function join(e: FormEvent) {
    e.preventDefault();
    const res = await fetch("/api/queue", { method: "POST", body: JSON.stringify({ name }) });
    setError(res.ok ? "" : await res.text());
    if (res.ok) setName("");
    load();
  }

  return (
    <main>
      <h1>Basyen Queue</h1>
      <form onSubmit={join}>
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="ชื่อทีม" />
        <button disabled={!name.trim()}>เข้าคิว</button>
      </form>
      {error && <p role="alert">{error}</p>}
      <p>ในสนาม: {view?.court.join(" vs ") || "ว่าง"}</p>
      <p>แชมป์พัก: {view?.champ || "-"}</p>
      <p>New: {view?.newQueue.join(", ") || "-"}</p>
      <p>Old: {view?.oldQueue.join(", ") || "-"}</p>
    </main>
  );
}
