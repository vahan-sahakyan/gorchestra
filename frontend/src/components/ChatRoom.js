import React, { useState, useEffect, useRef } from 'react';
import axios from 'axios';

const ChatRoom = ({ user, room }) => {
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState('');
  const [ws, setWs] = useState(null);
  const [users, setUsers] = useState([]);
  const [typingUsers, setTypingUsers] = useState(new Set());
  const messagesEndRef = useRef(null);
  const typingTimeoutRef = useRef(null);

  useEffect(() => {
    if (room) {
      fetchMessages();
      fetchRoomUsers();
      connectWebSocket();
    }

    return () => {
      if (ws) {
        ws.close();
      }
    };
  }, [room]);

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  const fetchMessages = async () => {
    try {
      const response = await axios.get(
        `/api/rooms/${room.id}/messages?user_id=${user.id}&limit=50&offset=0`
      );
      // Reverse to show newest at bottom
      setMessages(response.data.reverse() || []);
    } catch (error) {
      console.error('Error fetching messages:', error);
    }
  };

  const fetchRoomUsers = async () => {
    try {
      const response = await axios.get(`/api/rooms/${room.id}/users`);
      setUsers(response.data || []);
    } catch (error) {
      console.error('Error fetching room users:', error);
    }
  };

  const connectWebSocket = () => {
    const wsUrl = `ws://localhost:8080/ws?room_id=${room.id}&user_id=${user.id}`;
    const websocket = new WebSocket(wsUrl);

    websocket.onopen = () => {
      console.log('WebSocket connected');
    };

    websocket.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        handleWebSocketMessage(data);
      } catch (error) {
        console.error('Error parsing WebSocket message:', error);
      }
    };

    websocket.onclose = () => {
      console.log('WebSocket disconnected');
      // Attempt to reconnect after 3 seconds
      setTimeout(() => {
        if (room) {
          connectWebSocket();
        }
      }, 3000);
    };

    websocket.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    setWs(websocket);
  };

  const handleWebSocketMessage = (data) => {
    switch (data.event) {
      case 'message_new':
        if (data.data && data.data.message) {
          const newMessage = data.data.message;
          // Check if message already exists to prevent duplicates
          setMessages(prev => {
            const messageExists = prev.some(msg => msg.id === newMessage.id);
            if (!messageExists) {
              return [...prev, newMessage];
            }
            return prev;
          });
        }
        break;
      case 'user_typing':
        if (data.user_id !== user.id) {
          setTypingUsers(prev => {
            const newSet = new Set(prev);
            newSet.add(data.user_id);
            return newSet;
          });
          // Remove typing indicator after 3 seconds
          setTimeout(() => {
            setTypingUsers(prev => {
              const newSet = new Set(prev);
              newSet.delete(data.user_id);
              return newSet;
            });
          }, 3000);
        }
        break;
      case 'user_join':
        fetchRoomUsers();
        break;
      case 'user_leave':
        fetchRoomUsers();
        break;
      default:
        console.log('Unhandled WebSocket event:', data.event);
    }
  };

  const handleSendMessage = async (e) => {
    e.preventDefault();
    if (!newMessage.trim()) return;

    const messageContent = newMessage.trim();
    setNewMessage(''); // Clear input immediately

    try {
      const messageData = {
        content: messageContent,
        message_type: 'text'
      };

      // Send message to API - the WebSocket will handle adding it to the UI
      await axios.post(
        `/api/rooms/${room.id}/messages?user_id=${user.id}`,
        messageData
      );

    } catch (error) {
      console.error('Error sending message:', error);
      // Restore the message text if sending failed
      setNewMessage(messageContent);
    }
  };

  const handleTyping = () => {
    if (ws && ws.readyState === WebSocket.OPEN) {
      const typingData = {
        event: 'user_typing',
        room_id: room.id,
        user_id: user.id
      };
      ws.send(JSON.stringify(typingData));
    }

    // Update typing status in backend
    if (typingTimeoutRef.current) {
      clearTimeout(typingTimeoutRef.current);
    }

    axios.post(`/api/rooms/${room.id}/typing?user_id=${user.id}&is_typing=true`)
      .catch(console.error);

    typingTimeoutRef.current = setTimeout(() => {
      axios.post(`/api/rooms/${room.id}/typing?user_id=${user.id}&is_typing=false`)
        .catch(console.error);
    }, 1000);
  };

  const formatTime = (dateString) => {
    return new Date(dateString).toLocaleTimeString('en-US', {
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  const getTypingText = () => {
    const typingUsernames = Array.from(typingUsers)
      .map(userId => users.find(u => u.id === userId)?.username)
      .filter(Boolean);

    if (typingUsernames.length === 0) return '';
    if (typingUsernames.length === 1) return `${typingUsernames[0]} is typing...`;
    if (typingUsernames.length === 2) return `${typingUsernames.join(' and ')} are typing...`;
    return `${typingUsernames.length} people are typing...`;
  };

  return (
    <div className="chat-room">
      <div className="chat-header">
        <h2>{room.name}</h2>
        <div className="room-users">
          <span>👥 {users.length} users</span>
        </div>
      </div>

      <div className="messages-container">
        {messages.map((message) => (
          <div
            key={message.id}
            className={`message ${message.user_id === user.id ? 'own' : 'other'}`}
          >
            <div className="message-header">
              <span className="username">{message.user?.username || 'Unknown'}</span>
              <span className="timestamp">{formatTime(message.created_at)}</span>
            </div>
            <div className="message-content">{message.content}</div>
          </div>
        ))}
        
        {getTypingText() && (
          <div className="typing-indicator">
            {getTypingText()}
          </div>
        )}
        
        <div ref={messagesEndRef} />
      </div>

      <div className="message-input-container">
        <form onSubmit={handleSendMessage} className="message-input-form">
          <input
            type="text"
            value={newMessage}
            onChange={(e) => setNewMessage(e.target.value)}
            onKeyPress={handleTyping}
            placeholder={`Type a message in ${room.name}...`}
            className="message-input"
          />
          <button
            type="submit"
            className="send-btn"
            disabled={!newMessage.trim()}
          >
            Send
          </button>
        </form>
      </div>
    </div>
  );
};

export default ChatRoom;