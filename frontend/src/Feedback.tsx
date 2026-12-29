import { useState } from "react";
import { request, toast } from "./ui";

export default function Feedback() {
  const [message, setMessage] = useState("");
  const [sending, setSending] = useState(false);

  async function submit(e: { preventDefault(): void }) {
    e.preventDefault();
    setSending(true);
    if (await request("feedback", { message })) {
      setMessage("");
      toast("ส่งความคิดเห็นแล้ว ขอบคุณครับ");
    }
    setSending(false);
  }

  return (
    <details className="card">
      <summary>ส่งความคิดเห็น / แจ้งปัญหา</summary>
      <form className="card" onSubmit={submit}>
        <textarea aria-label="ความคิดเห็น" rows={4} maxLength={500} value={message}
          onChange={(e) => setMessage(e.target.value)} />
        <button className="btn primary" disabled={sending || !message.trim()}>
          {sending ? "กำลังส่ง…" : "ส่ง"}
        </button>
      </form>
    </details>
  );
}
