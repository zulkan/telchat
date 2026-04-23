import React, { useState } from 'react';
import { Link } from 'react-router-dom';
import { authAPI } from '../services/api';
import { useAuth } from '../context/AuthContext';
import './Auth.css';

const Login = () => {
  const [phoneNumber, setPhoneNumber] = useState('');
  const [loginCode, setLoginCode] = useState('');
  const [step, setStep] = useState(1); // 1: phone input, 2: code verification
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');

  const { login } = useAuth();

  const handleRequestCode = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const response = await authAPI.login({ phone_number: phoneNumber });
      setMessage(response.message);
      setStep(2);
    } catch (error) {
      setError(error.response?.data?.detail || 'Failed to send login code');
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyCode = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const response = await authAPI.verifyLogin({
        phone_number: phoneNumber,
        login_code: loginCode
      });
      
      login(response);
    } catch (error) {
      setError(error.response?.data?.detail || 'Invalid login code');
    } finally {
      setLoading(false);
    }
  };

  const handleBack = () => {
    setStep(1);
    setLoginCode('');
    setError('');
    setMessage('');
  };

  return (
    <div className="auth-container">
      <div className="auth-card">
        <h2>Login</h2>
        
        {step === 1 && (
          <form onSubmit={handleRequestCode}>
            <div className="form-group">
              <label htmlFor="phoneNumber">Phone Number</label>
              <input
                type="tel"
                id="phoneNumber"
                placeholder="+1234567890"
                value={phoneNumber}
                onChange={(e) => setPhoneNumber(e.target.value)}
                required
              />
            </div>

            {error && <div className="error-message">{error}</div>}

            <button type="submit" disabled={loading} className="auth-button">
              {loading ? 'Sending Code...' : 'Send Login Code'}
            </button>
          </form>
        )}

        {step === 2 && (
          <form onSubmit={handleVerifyCode}>
            <div className="message">{message}</div>
            
            <div className="form-group">
              <label htmlFor="loginCode">Login Code</label>
              <input
                type="text"
                id="loginCode"
                value={loginCode}
                onChange={(e) => setLoginCode(e.target.value)}
                placeholder="Enter 6-digit code"
                maxLength="6"
                required
              />
            </div>

            {error && <div className="error-message">{error}</div>}

            <div className="button-group">
              <button type="button" onClick={handleBack} className="secondary-button">
                Back
              </button>
              <button type="submit" disabled={loading} className="auth-button">
                {loading ? 'Verifying...' : 'Login'}
              </button>
            </div>
          </form>
        )}

        <p className="auth-link">
          Don't have an account? <Link to="/register">Register here</Link>
        </p>
      </div>
    </div>
  );
};

export default Login;