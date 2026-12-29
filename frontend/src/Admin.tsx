type Props = {
  court: string[];
  queued: string[];
  banned: string[];
  name: (id: string) => string;
  send: (path: string, id: string) => void;
};

export default function Admin({ court, queued, banned, name, send }: Props) {
  function remove(id: string) {
    if (window.confirm(`เอาทีม ${name(id)} ออก?`)) send("admin/remove", id);
  }

  return (
    <details className="card">
      <summary>เมนู Admin</summary>
      {court.map((id) => (
        <p key={id} className="row">
          {name(id)}{" "}
          <button className="btn" onClick={() => send("admin/checkin", id)}>check-in แทน</button>
          <button className="btn" disabled={court.length < 2} onClick={() => send("admin/finish", id)}>ให้แพ้</button>
          <button className="btn" onClick={() => remove(id)}>เอาออก</button>
        </p>
      ))}
      {queued.map((id) => (
        <p key={id} className="row">
          คิว: {name(id)}{" "}
          <button className="btn" onClick={() => send("admin/front", id)}>ขึ้นหัวคิว</button>
          <button className="btn" onClick={() => remove(id)}>เอาออก</button>
        </p>
      ))}
      {banned.map((id) => (
        <p key={id} className="row">
          ถูกแบน: {name(id)} <button className="btn" onClick={() => send("admin/unban", id)}>ปลดแบน</button>
        </p>
      ))}
    </details>
  );
}
