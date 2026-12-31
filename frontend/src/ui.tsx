// Small presentational parts: props in, callbacks out.
import { useEffect, useState } from "react";

let show: (message: string) => void = () => {};
export const toast = (message: string) => show(message);

export function Toaster() {
  const [message, setMessage] = useState("");
  useEffect(() => { show = setMessage; }, []);
  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => setMessage(""), 4000);
    return () => clearTimeout(t);
  }, [message]);
  return <div className="toast" role="status">{message}</div>;
}

const pending = new Set<string>();

// Shows progress at once and ignores repeat taps while a request is running.
export async function request(path: string, body: object = {}, method = "POST") {
  const key = method + path + JSON.stringify(body);
  if (pending.has(key)) return false;
  pending.add(key);
  document.body.classList.add("busy");
  try {
    const res = await fetch(`/api/${path}`, { method, body: JSON.stringify(body) });
    if (!res.ok) toast(await res.text());
    return res.ok;
  } catch {
    toast("เชื่อมต่อไม่ได้ ลองอีกครั้ง");
    return false;
  } finally {
    pending.delete(key);
    if (pending.size === 0) document.body.classList.remove("busy");
  }
}
