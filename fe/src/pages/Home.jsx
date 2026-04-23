import React, { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { botAPI } from '../services/api';
import Navigation from '../components/Navigation';

const Home = () => {
  const { user, logout } = useAuth();
  const [botStatus, setBotStatus] = useState(null);
  const [messages, setMessages] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchBotData();
  }, []);

  const fetchBotData = async () => {
    try {
      const [statusResponse, messagesResponse] = await Promise.all([
        botAPI.getStatus(),
        botAPI.getMessages()
      ]);
      
      setBotStatus(statusResponse);
      setMessages(messagesResponse.messages || []);
    } catch (error) {
      console.error('Failed to fetch bot data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = () => {
    logout();
  };

  const formatDate = (dateString) => {
    if (!dateString) return 'Unknown';
    return new Date(dateString).toLocaleDateString();
  };

  if (loading) {
    return (
      <>
        <Navigation />
        <div className="container py-3">
          <div className="d-flex justify-content-center align-items-center" style={{ minHeight: '200px' }}>
            <div className="spinner-border text-primary me-2" role="status">
              <span className="visually-hidden">Loading...</span>
            </div>
            <span>Loading...</span>
          </div>
        </div>
      </>
    );
  }

  return (
    <>
      <Navigation />
      <div className="container">
        <div className="py-3">
          <h1 className="h3 mb-3">Welcome to Telegram Bot Dashboard</h1>
          <div className="row g-3">
            <div className="col-12 col-lg-6">
              <div className="card h-100">
                <div className="card-header">User Information</div>
                <div className="card-body">
                  <div className="mb-2"><strong>Username:</strong> {user?.username}</div>
                  <div className="mb-2"><strong>Phone Number:</strong> {user?.phone_number}</div>
                  <div className="mb-2">
                    <strong>Verification Status:</strong>
                    <span className={`ms-2 badge ${user?.is_verified ? 'text-bg-success' : 'text-bg-secondary'}`}>
                      {user?.is_verified ? 'Verified' : 'Not Verified'}
                    </span>
                  </div>
                  <div className="mb-2"><strong>Account Created:</strong> {formatDate(user?.created_at)}</div>
                </div>
              </div>
            </div>

            <div className="col-12 col-lg-6">
              <div className="card h-100">
                <div className="card-header">Bot Status</div>
                <div className="card-body">
                  <div className="d-flex align-items-center gap-2 mb-2">
                    <span className={`badge ${botStatus?.status === 'connected' ? 'text-bg-success' : 'text-bg-danger'}`}>
                      {botStatus?.status === 'connected' ? 'Connected' : 'Disconnected'}
                    </span>
                    {botStatus?.message && <span className="text-muted">{botStatus.message}</span>}
                  </div>
                </div>
              </div>
            </div>

            <div className="col-12">
              <div className="card">
                <div className="card-header">Recent Bot Messages</div>
                <div className="card-body">
                  {messages.length > 0 ? (
                    <div className="list-group">
                      {messages.map((message, index) => (
                        <div key={index} className="list-group-item">
                          <div className="d-flex justify-content-between">
                            <div className="fw-semibold">From: {message.from}</div>
                            <div className="text-muted">{formatDate(message.timestamp)}</div>
                          </div>
                          <div className="mt-1">{message.message}</div>
                        </div>
                      ))}
                    </div>
                  ) : (
                    <p className="text-muted mb-0">No recent messages</p>
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </>
  );
};

export default Home;
