import React, { useState, useEffect } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate, useParams, useNavigate } from 'react-router-dom';
import axios from 'axios';
import Login from './components/Login';
import ChatRoom from './components/ChatRoom';
import RoomList from './components/RoomList';
import './App.css';

// Chat Layout Component that handles the main UI with routing
function ChatLayout({ user, onLogout }) {
  const [rooms, setRooms] = useState([]);
  const navigate = useNavigate();

  const handleRoomSelect = (room) => {
    navigate(`/room/${room.id}`);
  };

  return (
    <div className="app">
      <div className="app-header">
        <h1>Gorchestra Chat</h1>
        <div className="user-info">
          <span>Welcome, {user.username}!</span>
          <button onClick={onLogout} className="logout-btn">Logout</button>
        </div>
      </div>
      
      <div className="app-content">
        <div className="sidebar">
          <RoomList 
            user={user}
            rooms={rooms}
            setRooms={setRooms}
            onRoomSelect={handleRoomSelect}
          />
        </div>
        
        <div className="main-content">
          <Routes>
            <Route path="/room/:roomId" element={<ChatRoomWrapper user={user} />} />
            <Route path="/" element={
              <div className="no-room-selected">
                <h2>Select a room to start chatting</h2>
                <p>Choose a room from the sidebar or create a new one.</p>
              </div>
            } />
          </Routes>
        </div>
      </div>
    </div>
  );
}

// Wrapper component that fetches room data from URL params
function ChatRoomWrapper({ user }) {
  const { roomId } = useParams();
  const [room, setRoom] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    const fetchRoom = async () => {
      try {
        setLoading(true);
        const response = await axios.get(`/api/rooms/${roomId}?user_id=${user.id}`);
        setRoom(response.data);
        setError(null);
      } catch (err) {
        console.error('Error fetching room:', err);
        setError('Room not found or you do not have access to this room');
        setRoom(null);
      } finally {
        setLoading(false);
      }
    };

    if (roomId && user?.id) {
      fetchRoom();
    }
  }, [roomId, user?.id]);

  if (loading) {
    return (
      <div className="room-loading">
        <h2>Loading room...</h2>
      </div>
    );
  }

  if (error) {
    return (
      <div className="room-error">
        <h2>Error</h2>
        <p>{error}</p>
      </div>
    );
  }

  if (!room) {
    return (
      <div className="room-not-found">
        <h2>Room not found</h2>
        <p>The room you're looking for doesn't exist.</p>
      </div>
    );
  }

  return <ChatRoom user={user} room={room} />;
}

function App() {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // Check for saved user session
    const savedUser = localStorage.getItem('chatUser');
    if (savedUser) {
      try {
        setUser(JSON.parse(savedUser));
      } catch (error) {
        console.error('Error parsing saved user:', error);
        localStorage.removeItem('chatUser');
      }
    }
    setLoading(false);
  }, []);

  const handleLogin = (userData) => {
    setUser(userData);
    localStorage.setItem('chatUser', JSON.stringify(userData));
  };

  const handleLogout = () => {
    setUser(null);
    localStorage.removeItem('chatUser');
    window.location.href = '/'; // Force redirect to login
  };

  if (loading) {
    return (
      <div className="app-loading">
        <h2>Loading...</h2>
      </div>
    );
  }

  return (
    <Router>
      {!user ? (
        <Routes>
          <Route path="*" element={<Login onLogin={handleLogin} />} />
        </Routes>
      ) : (
        <Routes>
          <Route path="/*" element={<ChatLayout user={user} onLogout={handleLogout} />} />
        </Routes>
      )}
    </Router>
  );
}

export default App;