type Props = { behind: string[]; name: (id: string) => string; send: (path: string, id?: string) => void };

// Captain's options while waiting: give up one place, or swap with a team behind.
export default function QueueActions({ behind, name, send }: Props) {
  if (behind.length === 0) return null;
  return (
    <div className="row">
      <button className="btn" onClick={() => send("defer")}>ให้ทีมถัดไปก่อน</button>
      <select aria-label="สลับคิวกับทีม" value=""
        onChange={(e) => window.confirm(`สลับคิวกับทีม ${name(e.target.value)}?`) && send("swap", e.target.value)}>
        <option value="" disabled>สลับคิวกับ…</option>
        {behind.map((id) => <option key={id} value={id}>{name(id)}</option>)}
      </select>
    </div>
  );
}
