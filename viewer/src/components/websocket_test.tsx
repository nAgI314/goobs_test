import React, { useState, useEffect } from 'react';

export const WebSocketComponent = () => {
  const [messages, setMessages] = useState<string[]>([]);
  const [ws, setWs] = useState<WebSocket | null>(null);

  useEffect(() => {
    // WebSocketサーバーに接続
    // const socket = new WebSocket('ws://localhost:8080'); // このリポジトリだけで動作確認する場合
    const socket = new WebSocket('ws://localhost:8080/ws'); // donguriで動作確認する場合

    socket.onopen = () => {
      console.log('WebSocket connected');
      socket.send(JSON.stringify({ message: 'Hello Server!' }));
    };

    socket.onmessage = (event) => {
      console.log('Received:', event.data);
      setMessages((prev) => [...prev, event.data]);
    };

    socket.onclose = () => {
      console.log('WebSocket disconnected');
    };

    socket.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    // useEffectのクリーンアップでWebSocketを閉じる
    setWs(socket);
    return () => {
      socket.close();
    };
  }, []);

  return (
    <div style={{ padding: '20px' }}>
      <h2>WebSocket Messages</h2>
      <ul>
        {messages.map((msg, index) => (
          <li key={index}>{msg}</li>
        ))}
      </ul>
    </div>
  );
};

export default WebSocketComponent;
