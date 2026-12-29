import { useEffect, useState } from "react";
import TeamPanel from "./Team";
import Admin from "./Admin";
import { useLive } from "./live";

type State = { court: string[]; newQueue: string[]; oldQueue: string[]; champ: string; checkedIn: string[];
  arrived: Record<string, boolean>; secondsLeft: Record<string, number>; votes: Record<string, number>;
  votesNeeded: number; names: Record<string, string>; banned: Record<string, boolean>;
  resultVotes: Record<string, number>; resultVotesNeeded: number };
type Me = { me: { id: number }; admin: boolean; team: { id: number; captainId: number; members: unknown[] } | null };

export default function App() {
  const [view, setView] = useState<State>();
  const [me, setMe] = useState<Me | null>(null);
  const [error, setError] = useState("");
  const [loadedAt, setLoadedAt] = useState(Date.now());
  const [now, setNow] = useState(Date.now());

  // The countdown runs in the browser between server events.
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(t);
  }, []);

  async function load() {
    const [court, user] = await Promise.all([fetch("/api/court"), fetch("/api/me")]);
    if (court.ok) {
      setView(await court.json());
      setLoadedAt(Date.now());
    }
    setMe(user.ok ? await user.json() : null);
  }

  useLive(load);

  async function send(path: string, name = "") {
    const res = await fetch(`/api/${path}`, { method: "POST", body: JSON.stringify({ name }) });
    setError(res.ok ? "" : await res.text());
    await load();
  }

  const left = (id: string) =>
    Math.max(0, (view?.secondsLeft[id] ?? 0) - Math.max(0, Math.floor((now - loadedAt) / 1000)));
  const team = me?.team;
  const mine = team ? String(team.id) : "";
  const name = (id: string) => view?.names[id] ?? id;
  const list = (ids?: string[]) => ids?.map(name).join(", ") || "-";
  const court = view?.court ?? [];
  const registered = view ? [...view.court, ...view.newQueue, ...view.oldQueue, view.champ] : [];
  const playing = court.length === 2 && view?.checkedIn.length === 2;

  return (
    <main>
      <h1>Basyen Queue</h1>
      <TeamPanel />
      <hr />
      <p role="alert">{error}</p>
      {team && team.captainId === me?.me.id && team.members.length === 3 && !registered.includes(mine) && (
        <button onClick={() => send("queue")}>เข้าคิว</button>
      )}
      <h2>ในสนาม: {court.map(name).join(" vs ") || "ว่าง"}</h2>
      {view && court.map((id) => (
        <p key={id}>
          {name(id)}{" "}
          {view.checkedIn.includes(id) ? "✅ " : view.arrived[id] ? "รอทีมอื่นยืนยัน " : `เหลือ ${left(id)} วินาที `}
          {id === mine && !view.checkedIn.includes(id) && !view.arrived[id] && (
            <button onClick={() => send("arrive")}>เรามาถึงแล้ว</button>
          )}
          {id !== mine && registered.includes(mine) && view.arrived[id] && (
            <button onClick={() => send("confirm", id)}>ยืนยันว่ามาแล้ว</button>
          )}
          {id !== mine && registered.includes(mine) && !view.checkedIn.includes(id) && left(id) === 0 && (
            <button onClick={() => send("skip", id)}>vote ข้าม ({view.votes[id]}/{view.votesNeeded})</button>
          )}
          {playing && !court.includes(mine) && registered.includes(mine) && (
            <button onClick={() => send("result-vote", id)}>
              โหวตว่าแพ้ ({view.resultVotes[id] ?? 0}/{view.resultVotesNeeded})
            </button>
          )}
          {id === mine && playing && <button onClick={() => send("lost")}>เราแพ้</button>}
        </p>
      ))}
      <p>แชมป์พัก: {view?.champ ? name(view.champ) : "-"}</p>
      <p>New: {list(view?.newQueue)}</p>
      <p>Old: {list(view?.oldQueue)}</p>
      {view && me?.admin && (
        <Admin court={court} queued={[...view.newQueue, ...view.oldQueue]}
          banned={Object.keys(view.banned)} name={name} send={send} />
      )}
    </main>
  );
}
