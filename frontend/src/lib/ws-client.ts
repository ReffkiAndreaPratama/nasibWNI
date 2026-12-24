const WS_BASE_URL =
  process.env.NEXT_PUBLIC_WS_URL ?? "ws://localhost:8080/api/v1/chat/ws";

export function createChatSocket(onMessage: (data: string) => void): WebSocket {
  const ws = new WebSocket(WS_BASE_URL);
  ws.addEventListener("message", (event) => {
    if (typeof event.data === "string") {
      onMessage(event.data);
    }
  });
  return ws;
}
