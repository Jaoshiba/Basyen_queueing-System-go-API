import { useState } from "react";
import { useLive } from "./live";
import { request } from "./ui";

type User = { id: number; name: string };
type Team = { id: number; name: string; captainId: number; recruiting: boolean; members: User[]; guest: boolean };
type Request = { id: number; userId: number; kind: "invite" | "request"; teamName: string; userName: string };
type Overview = { me: User; teams: Team[]; requests: Request[]; open: Team[] };

export default function TeamPanel() {
  const [data, setData] = useState<Overview | null>();
  const [text, setText] = useState("");
  const [successor, setSuccessor] = useState<Record<number, number>>({});

  async function load() {
    try {
      const res = await fetch("/api/me");
      setData(res.ok ? await res.json() : null);
    } catch {
      // App shows the connection error.
    }
  }
  useLive(load);

  async function send(path: string, body: object = {}, method = "POST") {
    if (await request(path, body, method)) setText("");
    await load();
  }

  const field = (label: string, action: string, path: string) => (
    <form className="row" onSubmit={(e) => { e.preventDefault(); send(path, { name: text }); }}>
      <input aria-label={label} placeholder={label} maxLength={40} value={text} onChange={(e) => setText(e.target.value)} />
      <button className="btn primary" disabled={!text.trim()}>{action}</button>
    </form>
  );

  if (data === undefined) return <div className="card skeleton muted">กำลังโหลด…</div>;

  if (!data) {
    return (
      <section className="card">
        <h2>เข้าสู่ระบบเพื่อต่อคิว</h2>
        <a className="btn primary" href="/api/auth/line/login">เข้าสู่ระบบด้วย LINE</a>
        {import.meta.env.DEV && field("ชื่อทดสอบ", "login ทดสอบ", "login")}
      </section>
    );
  }

  const { me, teams, requests, open } = data;
  const captainsOne = teams.some((t) => t.captainId === me.id);

  return (
    <section className="card">
      <div className="row between">
        <p>{me.name} <span className="muted">#{me.id}</span></p>
        <button className="btn" onClick={() => send("logout")}>ออกจากระบบ</button>
      </div>

      {teams.map((team) => {
        const captain = team.captainId === me.id;
        const next = successor[team.id] ?? 0;
        return (
          <div key={team.id} className="side">
            <h2>ทีม {team.name} ({team.members.length + (team.guest ? 1 : 0)}/3)</h2>
            {team.members.map((m) => (
              <div key={m.id} className="row between">
                <span>{m.name} {m.id === team.captainId && "👑"}</span>
                {(captain || m.id === me.id) && (
                  <button className="btn danger" onClick={() => window.confirm("ยืนยันการนำออกจากทีม?") &&
                    send(`members/${m.id}`, { team: team.id, successor: next }, "DELETE")}>
                    {m.id !== me.id ? "เตะออก" : team.members.length === 1 ? "ยุบทีม" : "ออกจากทีม"}
                  </button>
                )}
              </div>
            ))}
            {captain && team.members.length > 1 && (
              <label className="row">
                หัวหน้าคนใหม่ (ถ้าจะออก)
                <select value={next} onChange={(e) => setSuccessor({ ...successor, [team.id]: Number(e.target.value) })}>
                  <option value={0}>- เลือก -</option>
                  {team.members.filter((m) => m.id !== me.id).map((m) => <option key={m.id} value={m.id}>{m.name}</option>)}
                </select>
              </label>
            )}
            {captain && team.members.length === 2 && (
              <label className="row">
                <input type="checkbox" style={{ flex: "none" }} checked={team.guest}
                  onChange={(e) => send("teams/guest", { on: e.target.checked })} />
                มีผู้เล่นหน้างานที่ไม่มีมือถือ 1 คน
              </label>
            )}
            {captain && team.members.length < 3 && (
              <>
                <label className="row">
                  <input type="checkbox" style={{ flex: "none" }} checked={team.recruiting}
                    onChange={(e) => send("teams/recruiting", { on: e.target.checked })} />
                  ประกาศหาสมาชิก
                </label>
                {field("ชื่อ หรือ #รหัส", "ชวน", "teams/invite")}
              </>
            )}
          </div>
        );
      })}

      {!captainsOne && field("ชื่อทีมใหม่", "สร้างทีม", "teams")}
      <h3>ทีมที่หาสมาชิก</h3>
      {open.length === 0 && <p className="muted">ยังไม่มีทีมประกาศ</p>}
      {open.map((t) => (
        <div key={t.id} className="row between">
          <span>{t.name}</span>
          <button className="btn" onClick={() => send(`teams/${t.id}/join`)}>ขอเข้าทีม</button>
        </div>
      ))}

      {requests.map((r) => {
        const mine = r.userId === me.id;
        const canAccept = r.kind === "invite" ? mine : !mine;
        return (
          <div key={r.id} className="side">
            <p>{r.kind === "invite" ? `ชวน ${r.userName} เข้าทีม ${r.teamName}` : `${r.userName} ขอเข้าทีม ${r.teamName}`}</p>
            <div className="row">
              {canAccept && <button className="btn primary" onClick={() => send(`requests/${r.id}`, { accept: true })}>รับ</button>}
              <button className="btn" onClick={() => send(`requests/${r.id}`, { accept: false })}>{canAccept ? "ปฏิเสธ" : "ยกเลิก"}</button>
            </div>
          </div>
        );
      })}
    </section>
  );
}
