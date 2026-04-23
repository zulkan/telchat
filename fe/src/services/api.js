import axios from 'axios';

// Prefer Vite env var, fallback to localhost
const API_BASE_URL = import.meta?.env?.VITE_API_BASE_URL || 'http://localhost:8000';

// Create axios instance
const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add token to requests if available
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Handle token expiration
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// Auth API calls
export const authAPI = {
  register: async (userData) => {
    const response = await api.post('/auth/register', userData);
    return response.data;
  },

  verifyPhone: async (verificationData) => {
    const response = await api.post('/auth/verify-phone', verificationData);
    return response.data;
  },

  login: async (phoneData) => {
    const response = await api.post('/auth/login', phoneData);
    return response.data;
  },

  verifyLogin: async (loginData) => {
    const response = await api.post('/auth/verify-login', loginData);
    return response.data;
  },

  getProfile: async () => {
    const response = await api.get('/auth/profile');
    return response.data;
  },
};

// Bot API calls
export const botAPI = {
  getStatus: async () => {
    const response = await api.get('/bot/status');
    return response.data;
  },

  getMessages: async () => {
    const response = await api.get('/bot/messages');
    return response.data;
  },

  sendMessage: async (userId, message) => {
    const response = await api.post(`/bot/send-message/${userId}`, { text: message });
    return response.data;
  },
};

// Expense API calls
export const expenseAPI = {
  getWallets: async () => {
    const response = await api.get('/expenses/wallets');
    return response.data;
  },

  createWallet: async (walletData) => {
    const response = await api.post('/expenses/wallets', walletData);
    return response.data;
  },

  getTransactions: async (params = {}) => {
    const response = await api.get('/expenses/transactions', {
      params
    });
    return response.data;
  },

  addTransaction: async (txData) => {
    // txData: { description, amount, transaction_date, wallet_name? }
    const response = await api.post('/expenses/transactions', txData);
    return response.data;
  },

  getSummary: async () => {
    const response = await api.get('/expenses/summary');
    return response.data;
  },
  exportCsvUrl: (params = {}) => {
    const qs = new URLSearchParams(params).toString();
    return `${API_BASE_URL}/expenses/export${qs ? `?${qs}` : ''}`;
  }
};

// Category API
export const categoriesAPI = {
  list: async () => {
    const response = await api.get('/categories/');
    return response.data;
  },
  create: async (data) => {
    const response = await api.post('/categories/', data);
    return response.data;
  },
  remove: async (id) => {
    const response = await api.delete(`/categories/${id}`);
    return response.data;
  },
  autoCategorize: async (limit) => {
    const response = await api.post('/categories/auto-categorize', null, { params: { limit } });
    return response.data;
  },
  suggest: async (limit) => {
    const response = await api.get('/categories/suggest', { params: { limit } });
    return response.data;
  },
  createBatch: async (names) => {
    const response = await api.post('/categories/create-batch', { names });
    return response.data;
  },
};

// Budget API
export const budgetsAPI = {
  list: async () => {
    const response = await api.get('/budgets/');
    return response.data;
  },
  create: async (data) => {
    const response = await api.post('/budgets/', data);
    return response.data;
  },
};

export default api;
