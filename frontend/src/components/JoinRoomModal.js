import React, { useState, useEffect } from 'react';
import axios from 'axios';

const JoinRoomModal = ({ user, onJoinRoom, onClose }) => {
  const [allRooms, setAllRooms] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchAllRooms();
  }, []);

  const fetchAllRooms = async () => {
    try {
      setLoading(true);
      // We need a new endpoint to get all public rooms
      const response = await axios.get('/api/rooms/public');
      setAllRooms(response.data || []);
    } catch (err) {
      setError('Failed to fetch rooms');
      console.error('Error fetching rooms:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleJoinRoom = async (room) => {
    try {
      await onJoinRoom(room);
      onClose();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to join room');
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal-content" onClick={e => e.stopPropagation()}>
        <div className="modal-header">
          <h3>Join Existing Room</h3>
          <button className="close-btn" onClick={onClose}>×</button>
        </div>

        <div className="join-room-content">
          {loading ? (
            <div style={{ padding: '1rem', textAlign: 'center' }}>Loading rooms...</div>
          ) : error ? (
            <div className="error-message">{error}</div>
          ) : allRooms.length === 0 ? (
            <div style={{ padding: '1rem', textAlign: 'center' }}>No public rooms available</div>
          ) : (
            <div className="available-rooms">
              {allRooms.map(room => (
                <div key={room.id} className="room-item-modal">
                  <div className="room-info">
                    <div className="room-name">{room.name}</div>
                    {room.description && (
                      <div className="room-description">{room.description}</div>
                    )}
                    <div className="room-meta">
                      Created by: {room.creator?.username || 'Unknown'}
                    </div>
                  </div>
                  <button 
                    className="join-btn"
                    onClick={() => handleJoinRoom(room)}
                  >
                    Join
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};

export default JoinRoomModal;