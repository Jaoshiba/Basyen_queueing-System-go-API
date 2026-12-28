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
    <section>
      <h2>Admin</h2>
      {court.map((id) => (
        <p key={id}>
          {name(id)}{" "}
          <button onClick={() => send("admin/checkin", id)}>check-in แทน</button>
          <button disabled={court.length < 2} onClick={() => send("admin/finish", id)}>ให้แพ้</button>
          <button onClick={() => remove(id)}>เอาออก</button>
        </p>
      ))}
      {queued.map((id) => (
        <p key={id}>
          คิว: {name(id)}{" "}
          <button onClick={() => send("admin/front", id)}>ขึ้นหัวคิว</button>
          <button onClick={() => remove(id)}>เอาออก</button>
        </p>
      ))}
      {banned.map((id) => (
        <p key={id}>
          ถูกแบน: {name(id)} <button onClick={() => send("admin/unban", id)}>ปลดแบน</button>
        </p>
      ))}
    </section>
  );
}
