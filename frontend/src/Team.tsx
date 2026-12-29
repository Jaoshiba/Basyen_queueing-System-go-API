import { useEffect, useState } from "react";

type User = { id: number; name: string };
type Team = { id: number; name: string; captainId: number; recruiting: boolean; members: User[] };
type Request = { id: number; userId: number; kind: "invite" | "request"; teamName: string; userName: string };
type Overview = { me: User; team: Team | null; requests: Request[]; open: Team[] };

export default function TeamPanel() {
  const [data, setData] = useState<Overview | null>(null);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [successor, setSuccessor] = useState(0);

  async function load() {
    const res = await fetch("/api/me");
    setData(res.ok ? await res.json() : null);
  }

  useEffect(() => {
    load();
    const t = setInterval(load, 3000);
    return () => clearInterval(t);
  }, []);

  async function send(path: string, body: object = {}, method = "POST") {
    const res = await fetch(`/api/${path}`, { method, body: JSON.stringify(body) });
    setError(res.ok ? "" : await res.text());
    if (res.ok) setText("");
    await load();
  }

  const input = (placeholder: string) => (
    <input value={text} onChange={(e) => setText(e.target.value)} placeholder={placeholder} />
  );

  if (!data) {
    return (
      <section>
        <p><a href="/api/auth/line/login">เข้าสู่ระบบด้วย LINE</a></p>
        <h2>Login (ทดสอบ)</h2>
        {input("ชื่อผู้ใช้")}
        <button onClick={() => send("login", { name: text })}>เข้าสู่ระบบ</button>
        <p role="alert">{error}</p>
      </section>
    );
  }

  const { me, team, requests, open } = data;
  const captain = team?.captainId === me.id;

  return (
    <section>
      <p>{me.name} (รหัส #{me.id}) <button onClick={() => send("logout")}>ออกจากระบบ</button></p>
      <p role="alert">{error}</p>

      {team ? (
        <>
          <h2>ทีม {team.name} ({team.members.length}/3)</h2>
          <ul>
            {team.members.map((m) => (
              <li key={m.id}>
                {m.name} {m.id === team.captainId && "(หัวหน้า)"}{" "}
                {(captain || m.id === me.id) && (
                  <button onClick={() => send(`members/${m.id}`, { successor }, "DELETE")}>
                    {m.id !== me.id ? "เตะออก" : team.members.length === 1 ? "ยุบทีม" : "ออกจากทีม"}
                  </button>
                )}
              </li>
            ))}
          </ul>
          {captain && team.members.length > 1 && (
            <p>
              ถ้าจะออก ให้เลือกหัวหน้าคนใหม่{" "}
              <select value={successor} onChange={(e) => setSuccessor(Number(e.target.value))}>
                <option value={0}>- เลือก -</option>
                {team.members.filter((m) => m.id !== me.id).map((m) => (
                  <option key={m.id} value={m.id}>{m.name}</option>
                ))}
              </select>
            </p>
          )}
          {captain && (
            <>
              <label>
                <input type="checkbox" checked={team.recruiting}
                  onChange={(e) => send("teams/recruiting", { on: e.target.checked })} />
                ประกาศหาสมาชิก
              </label>
              <p>{input("ชื่อ หรือ #รหัส ที่จะชวน")}
                <button onClick={() => send("teams/invite", { name: text })}>ชวน</button></p>
            </>
          )}
        </>
      ) : (
        <>
          <p>{input("ชื่อทีมใหม่")}
            <button onClick={() => send("teams", { name: text })}>สร้างทีม</button></p>
          <h3>ทีมที่หาสมาชิก</h3>
          {open.map((t) => (
            <p key={t.id}>{t.name} <button onClick={() => send(`teams/${t.id}/join`)}>ขอเข้าทีม</button></p>
          ))}
        </>
      )}

      {requests.map((r) => {
        const mine = r.userId === me.id;
        const canAccept = r.kind === "invite" ? mine : !mine;
        return (
          <p key={r.id}>
            {r.kind === "invite" ? `ชวน ${r.userName} เข้าทีม ${r.teamName}` : `${r.userName} ขอเข้าทีม ${r.teamName}`}{" "}
            {canAccept && <button onClick={() => send(`requests/${r.id}`, { accept: true })}>รับ</button>}
            <button onClick={() => send(`requests/${r.id}`, { accept: false })}>{canAccept ? "ปฏิเสธ" : "ยกเลิก"}</button>
          </p>
        );
      })}
    </section>
  );
}
