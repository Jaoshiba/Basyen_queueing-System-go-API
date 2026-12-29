import { useEffect, useState } from "react";
import TeamPanel from "./Team";
import Admin from "./Admin";
import Feedback from "./Feedback";
import { useLive } from "./live";
import { request } from "./ui";

type State = { court: string[]; newQueue: string[]; oldQueue: string[]; champ: string; checkedIn: string[];
  arrived: Record<string, boolean>; secondsLeft: Record<string, number>; votes: Record<string, number>;
  votesNeeded: number; names: Record<string, string>; banned: Record<string, boolean>;
  resultVotes: Record<string, number>; resultVotesNeeded: number };
type Me = { me: { id: number }; admin: boolean; team: { id: number; captainId: number; members: unknown[] } | null };

export default function App() {
  const [view, setView] = useState<State>();
  const [me, setMe] = useState<Me | null>(null);
  const [offline, setOffline] = useState(false);
  const [loadedAt, setLoadedAt] = useState(Date.now());
  const [now, setNow] = useState(Date.now());

  // The countdown runs in the browser between server events.
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(t);
  }, []);

  async function load() {
    try {
      const [court, user] = await Promise.all([fetch("/api/court"), fetch("/api/me")]);
      if (court.ok) {
        setView(await court.json());
        setLoadedAt(Date.now());
      }
      setOffline(!court.ok);
      setMe(user.ok ? await user.json() : null);
    } catch {
      setOffline(true);
    }
  }

  useLive(load);

  async function send(path: string, name = "") {
    await request(path, { name });
    await load();
  }

  const left = (id: string) =>
    Math.max(0, (view?.secondsLeft[id] ?? 0) - Math.max(0, Math.floor((now - loadedAt) / 1000)));
  const team = me?.team;
  const mine = team ? String(team.id) : "";
  const name = (id: string) => view?.names[id] ?? id;
  const court = view?.court ?? [];
  const registered = view ? [...view.court, ...view.newQueue, ...view.oldQueue, view.champ] : [];
  const playing = court.length === 2 && view?.checkedIn.length === 2;

  const waiting = [["คิวทีมใหม่", view?.newQueue ?? []], ["คิวทีมเก่า", view?.oldQueue ?? []]] as const;
  const mySpot = waiting.map(([title, ids]) => ids.includes(mine) ? `${title} ลำดับที่ ${ids.indexOf(mine) + 1}` : "").join("");
  const canQueue = team && team.captainId === me?.me.id && team.members.length === 3 && !registered.includes(mine);

  return (
    <main>
      <h1>🏀 Basyen Queue</h1>
      {offline && (
        <div className="card" role="alert">
          เชื่อมต่อ server ไม่ได้ <button className="btn" onClick={load}>ลองใหม่</button>
        </div>
      )}
      {!view ? (
        <div className="card skeleton muted">กำลังโหลด…</div>
      ) : (
        <section className="card" aria-labelledby="court-title">
          <h2 id="court-title">ในสนาม</h2>
          {court.length === 0 && <p className="muted">สนามว่าง รอครบ 2 ทีม</p>}
          <div className="court">
            {court.map((id) => {
              const checked = view.checkedIn.includes(id);
              const other = id !== mine && registered.includes(mine);
              return (
                <div key={id} className={id === mine ? "side mine" : "side"}>
                  <p className="team">{name(id)}</p>
                  {checked ? <p className="ok">✓ พร้อมเล่น</p>
                    : view.arrived[id] ? <p className="muted">รอทีมอื่นยืนยัน</p>
                    : <p className="muted timer">{left(id) > 0 ? `รอ check-in ${left(id)} วินาที` : "หมดเวลา check-in"}</p>}
                  {id === mine && !checked && !view.arrived[id] && (
                    <button className="btn primary" onClick={() => send("arrive")}>เรามาถึงแล้ว</button>
                  )}
                  {other && !checked && view.arrived[id] && (
                    <button className="btn primary" onClick={() => send("confirm", id)}>ยืนยันว่ามาแล้ว</button>
                  )}
                  {other && !checked && left(id) === 0 && (
                    <button className="btn danger" onClick={() => send("skip", id)}>
                      โหวตข้าม ({view.votes[id]}/{view.votesNeeded})
                    </button>
                  )}
                  {playing && !court.includes(mine) && registered.includes(mine) && (
                    <button className="btn" onClick={() => send("result-vote", id)}>
                      โหวตว่าทีมนี้แพ้ ({view.resultVotes[id] ?? 0}/{view.resultVotesNeeded})
                    </button>
                  )}
                  {id === mine && playing && (
                    <button className="btn primary" onClick={() => window.confirm("ยืนยันว่าทีมเราแพ้?") && send("lost")}>เราแพ้</button>
                  )}
                </div>
              );
            })}
          </div>
        </section>
      )}

      {canQueue && <button className="btn primary" onClick={() => send("queue")}>เข้าคิว</button>}
      {mySpot && <p className="card mine">ทีมของคุณอยู่{mySpot}</p>}

      {view && (
        <section className="card">
          {view.champ && <p>👑 แชมป์พัก: <strong>{name(view.champ)}</strong></p>}
          {waiting.map(([title, ids]) => (
            <div key={title}>
              <h2>{title} ({ids.length})</h2>
              {ids.length === 0 ? <p className="muted">ยังไม่มีทีมรอ</p> : (
                <ol>{ids.map((id) => <li key={id}>{name(id)}{id === mine && " (ทีมคุณ)"}</li>)}</ol>
              )}
            </div>
          ))}
        </section>
      )}

      <TeamPanel />
      {me && <Feedback />}
      {view && me?.admin && (
        <Admin court={court} queued={[...view.newQueue, ...view.oldQueue]}
          banned={Object.keys(view.banned)} name={name} send={send} />
      )}
    </main>
  );
}
