import { useEffect } from "react";

const listeners = new Set<() => void>();
let source: EventSource | undefined;

// useLive calls load on every server change, sharing one connection per tab.
export function useLive(load: () => void) {
  useEffect(() => {
    listeners.add(load);
    if (!source) {
      source = new EventSource("/api/events");
      source.onmessage = () => listeners.forEach((f) => f());
    }
    load();
    const fallback = setInterval(load, 30000);
    return () => {
      clearInterval(fallback);
      listeners.delete(load);
      if (listeners.size === 0) {
        source?.close();
        source = undefined;
      }
    };
  }, []);
}
