import React, { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import axios from 'axios';
import CreateRoomModal from './CreateRoomModal';
import JoinRoomModal from './JoinRoomModal';

const RoomList = ({ user, rooms, setRooms, onRoomSelect }) => {
  const { roomId } = useParams();
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [showJoinModal, setShowJoinModal] = useState(false);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    fetchRooms();
  }, [user.id]); // eslint-disable-line react-hooks/exhaustive-deps

  const fetchRooms = async () => {
    try {
      setLoading(true);
      const response = await axios.get(`/api/rooms?user_id=${user.id}`);
      setRooms(response.data || []);
    } catch (error) {
      console.error('Error fetching rooms:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleCreateRoom = async (roomData) => {
    try {
      const response = await axios.post(`/api/rooms?user_id=${user.id}`, roomData);
      setRooms([...rooms, response.data]);
      setShowCreateModal(false);
      
      // Auto-join the created room
      onRoomSelect(response.data);
    } catch (error) {
      console.error('Error creating room:', error);
      throw error;
    }
  };

  const handleRoomClick = async (room) => {
    try {
      // Join room if not already a member
      await axios.post(`/api/rooms/${room.id}/join?user_id=${user.id}`);
      onRoomSelect(room);
    } catch (error) {
      console.error('Error joining room:', error);
    }
  };

  const handleJoinRoom = async (room) => {
    try {
      await axios.post(`/api/rooms/${room.id}/join?user_id=${user.id}`);
      // Refresh rooms list
      fetchRooms();
      setShowJoinModal(false);
      onRoomSelect(room);
    } catch (error) {
      console.error('Error joining room:', error);
      throw error;
    }
  };

  return (
    <div className="room-list">
      <div className="room-list-header">
        <h3>Rooms</h3>
        <div className="room-buttons">
          <button 
            className="join-room-btn"
            onClick={() => setShowJoinModal(true)}
            style={{ marginRight: '0.5rem' }}
          >
            Join
          </button>
          <button 
            className="create-room-btn"
            onClick={() => setShowCreateModal(true)}
          >
            + Create
          </button>
        </div>
      </div>

      <div className="rooms-container">
        {loading ? (
          <div style={{ padding: '1rem', color: '#ecf0f1', textAlign: 'center' }}>
            Loading rooms...
          </div>
        ) : rooms.length === 0 ? (
          <div style={{ padding: '1rem', color: '#ecf0f1', textAlign: 'center' }}>
            No rooms available.<br />Create your first room!
          </div>
        ) : (
          rooms.map(room => (
            <div
              key={room.id}
              className={`room-item ${roomId === room.id.toString() ? 'active' : ''}`}
              onClick={() => handleRoomClick(room)}
            >
              <div className="room-name">{room.name}</div>
              {room.description && (
                <div className="room-description">{room.description}</div>
              )}
            </div>
          ))
        )}
      </div>

      {showCreateModal && (
        <CreateRoomModal
          onCreateRoom={handleCreateRoom}
          onClose={() => setShowCreateModal(false)}
        />
      )}

      {showJoinModal && (
        <JoinRoomModal
          user={user}
          onJoinRoom={handleJoinRoom}
          onClose={() => setShowJoinModal(false)}
        />
      )}
    </div>
  );
};

export default RoomList;