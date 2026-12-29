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

export async function request(path: string, body: object = {}, method = "POST") {
  try {
    const res = await fetch(`/api/${path}`, { method, body: JSON.stringify(body) });
    if (!res.ok) toast(await res.text());
    return res.ok;
  } catch {
    toast("เชื่อมต่อไม่ได้ ลองอีกครั้ง");
    return false;
  }
}
