import React, { useState, useEffect } from 'react';
import { expenseAPI, categoriesAPI, budgetsAPI } from '../services/api';
import Navigation from '../components/Navigation';

const Expenses = () => {
  const [activeTab, setActiveTab] = useState('overview');
  const [summary, setSummary] = useState(null);
  const [wallets, setWallets] = useState([]);
  const [transactions, setTransactions] = useState([]);
  const [categories, setCategories] = useState([]);
  const [budgets, setBudgets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Form states
  const [showCreateWallet, setShowCreateWallet] = useState(false);
  const [newWalletName, setNewWalletName] = useState('');
  const [createWalletLoading, setCreateWalletLoading] = useState(false);
  // Add Transaction form state
  const [showAddTransaction, setShowAddTransaction] = useState(false);
  const [txDescription, setTxDescription] = useState('');
  const [txAmount, setTxAmount] = useState('');
  const [txDateTime, setTxDateTime] = useState(''); // datetime-local value
  const [txWalletName, setTxWalletName] = useState('');
  const [txCategoryId, setTxCategoryId] = useState('');
  const [addTxLoading, setAddTxLoading] = useState(false);
  const [genCatLoading, setGenCatLoading] = useState(false);
  const [newCategoryName, setNewCategoryName] = useState('');
  const [suggested, setSuggested] = useState([]);

  // Filters
  const [filterStart, setFilterStart] = useState('');
  const [filterEnd, setFilterEnd] = useState('');
  const [filterWalletId, setFilterWalletId] = useState('');
  const [filterQ, setFilterQ] = useState('');
  const [filterCategoryId, setFilterCategoryId] = useState('');

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    try {
      setLoading(true);
      const [summaryData, walletsData, transactionsData, categoriesData, budgetsData] = await Promise.all([
        expenseAPI.getSummary(),
        expenseAPI.getWallets(),
        expenseAPI.getTransactions({ limit: 20 }),
        categoriesAPI.list(),
        budgetsAPI.list(),
      ]);

      setSummary(summaryData);
      setWallets(walletsData);
      setTransactions(transactionsData);
      setCategories(categoriesData);
      setBudgets(budgetsData);
      setError(null);
    } catch (error) {
      console.error('Failed to fetch expense data:', error);
      setError('Failed to load expense data. Please try again.');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateWallet = async (e) => {
    e.preventDefault();
    if (!newWalletName.trim()) return;

    try {
      setCreateWalletLoading(true);
      await expenseAPI.createWallet({ name: newWalletName.trim() });
      setNewWalletName('');
      setShowCreateWallet(false);
      await fetchData(); // Refresh data
    } catch (error) {
      console.error('Failed to create wallet:', error);
      setError('Failed to create wallet. Please try again.');
    } finally {
      setCreateWalletLoading(false);
    }
  };

  const handleAddTransaction = async (e) => {
    e.preventDefault();
    if (!txDescription.trim() || !txAmount || !txDateTime) return;

    try {
      setAddTxLoading(true);
      const payload = {
        description: txDescription.trim(),
        // send as string to preserve precision for Decimal
        amount: txAmount.trim(),
        transaction_date: new Date(txDateTime).toISOString(),
      };
      if (txWalletName.trim()) payload.wallet_name = txWalletName.trim();
      if (txCategoryId) payload.category_id = parseInt(txCategoryId, 10);

      await expenseAPI.addTransaction(payload);
      // Reset form and refresh data
      setTxDescription('');
      setTxAmount('');
      setTxDateTime('');
      setTxWalletName('');
      setShowAddTransaction(false);
      await fetchData();
    } catch (error) {
      console.error('Failed to add transaction:', error);
      setError('Failed to add transaction. Please try again.');
    } finally {
      setAddTxLoading(false);
    }
  };

  const formatAmount = (amount) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD'
    }).format(amount);
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  if (loading) {
    return (
      <>
        <Navigation />
        <div className="container py-3">
          <div className="alert alert-info">Loading expenses...</div>
        </div>
      </>
    );
  }

  return (
    <>
      <Navigation />
      <div className="container py-3">
      <header className="mb-3">
        <h1 className="h3 mb-1">💰 Expense Tracker</h1>
        <p className="text-muted mb-0">Manage your expenses tracked via Telegram bot</p>
      </header>

      {error && (
        <div className="alert alert-danger d-flex justify-content-between align-items-center">
          <span>{error}</span>
          <button onClick={fetchData} className="btn btn-sm btn-light">Retry</button>
        </div>
      )}

      <ul className="nav nav-tabs mb-3">
        <li className="nav-item">
          <button className={`nav-link ${activeTab === 'overview' ? 'active' : ''}`} onClick={() => setActiveTab('overview')}>Overview</button>
        </li>
        <li className="nav-item">
          <button className={`nav-link ${activeTab === 'transactions' ? 'active' : ''}`} onClick={() => setActiveTab('transactions')}>Transactions</button>
        </li>
        <li className="nav-item">
          <button className={`nav-link ${activeTab === 'categories' ? 'active' : ''}`} onClick={() => setActiveTab('categories')}>Categories</button>
        </li>
        <li className="nav-item">
          <button className={`nav-link ${activeTab === 'wallets' ? 'active' : ''}`} onClick={() => setActiveTab('wallets')}>Wallets</button>
        </li>
        <li className="nav-item">
          <button className={`nav-link ${activeTab === 'help' ? 'active' : ''}`} onClick={() => setActiveTab('help')}>Help</button>
        </li>
      </ul>

      <div>
        {activeTab === 'overview' && (
          <div>
            <div className="row g-3 mb-3">
              <div className="col-12 col-md-4">
                <div className="card h-100">
                  <div className="card-body">
                    <h6 className="card-title">This Month</h6>
                    <div className="display-6">{formatAmount(summary?.monthly_total || 0)}</div>
                  </div>
                </div>
              </div>
              <div className="col-12 col-md-4">
                <div className="card h-100">
                  <div className="card-body">
                    <h6 className="card-title">Total Transactions</h6>
                    <div className="fs-1 fw-semibold">{summary?.total_transactions || 0}</div>
                  </div>
                </div>
              </div>
              <div className="col-12 col-md-4">
                <div className="card h-100">
                  <div className="card-body">
                    <h6 className="card-title">Wallets</h6>
                    <div className="fs-1 fw-semibold">{summary?.wallet_count || 0}</div>
                  </div>
                </div>
              </div>
            </div>

            <div className="card">
              <div className="card-header">Recent Transactions</div>
              <div className="card-body">
                {transactions.slice(0, 5).map((transaction) => (
                  <div key={transaction.id} className="d-flex justify-content-between border-bottom py-2">
                    <div>
                      <div className="fw-semibold">{transaction.description}</div>
                      <div className="text-muted small">{transaction.wallet.name}</div>
                    </div>
                    <div className="text-end">
                      <div className="fw-semibold">{formatAmount(transaction.amount)}</div>
                      <div className="text-muted small">{formatDate(transaction.transaction_date)}</div>
                    </div>
                  </div>
                ))}
                {transactions.length === 0 && (
                  <p className="text-muted mb-0">No transactions yet. Use the Telegram bot to add expenses!</p>
                )}
              </div>
            </div>

            {/* Budgets overview */}
            <div className="card mt-3">
              <div className="card-header">Budgets</div>
              <div className="card-body">
                {budgets.length > 0 ? (
                  <div className="vstack gap-3">
                    {budgets.map(b => {
                      const spent = Number(b.spent_this_month || 0);
                      const limit = Number(b.monthly_limit || 0);
                      const pct = limit > 0 ? Math.min(100, Math.round((spent / limit) * 100)) : 0;
                      return (
                        <div key={b.id}>
                          <div className="d-flex justify-content-between mb-1">
                            <div className="fw-semibold">{b.category_id ? `Category #${b.category_id}` : (b.wallet_id ? `Wallet #${b.wallet_id}` : 'Budget')}</div>
                            <div className="text-muted">{spent.toFixed(2)} / {limit.toFixed(2)}</div>
                          </div>
                          <div className="progress" role="progressbar" aria-valuenow={pct} aria-valuemin="0" aria-valuemax="100">
                            <div className={`progress-bar ${pct > 90 ? 'bg-danger' : pct > 70 ? 'bg-warning' : 'bg-success'}`} style={{ width: `${pct}%` }}>
                              {pct}%
                            </div>
                          </div>
                        </div>
                      );
                    })}
                  </div>
                ) : (
                  <p className="text-muted mb-0">No budgets yet.</p>
                )}
              </div>
            </div>

            {/* Quick add budget */}
            <div className="card mt-3">
              <div className="card-body">
                <div className="row g-2 align-items-end">
                  <div className="col-12 col-md-6">
                    <label className="form-label">Budget Category</label>
                    <select className="form-select" id="budgetCategory">
                      <option value="">Select category</option>
                      {categories.map(c => (
                        <option key={c.id} value={c.id}>{c.name}</option>
                      ))}
                    </select>
                  </div>
                  <div className="col-12 col-md-3">
                    <label className="form-label">Monthly Limit</label>
                    <input type="text" inputMode="decimal" className="form-control" id="budgetLimit" placeholder="e.g. 200.00" />
                  </div>
                  <div className="col-12 col-md-3">
                    <button
                      className="btn btn-success w-100"
                      onClick={async () => {
                        const catEl = document.getElementById('budgetCategory');
                        const limEl = document.getElementById('budgetLimit');
                        if (!catEl || !limEl) return;
                        const cid = catEl.value;
                        const lim = limEl.value;
                        if (!cid || !lim) return alert('Select category and enter limit');
                        try {
                          await budgetsAPI.create({ category_id: parseInt(cid, 10), monthly_limit: lim });
                          const updated = await budgetsAPI.list();
                          setBudgets(updated);
                          limEl.value = '';
                        } catch (e) {
                          console.error('Failed to create budget', e);
                          alert('Failed to create budget');
                        }
                      }}
                    >
                      Add Budget
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}

        {activeTab === 'categories' && (
          <div>
            <div className="card mb-3">
              <div className="card-header d-flex justify-content-between align-items-center">
                <span>Generate Category Suggestions</span>
                <button
                  className="btn btn-sm btn-outline-success"
                  disabled={genCatLoading}
                  onClick={async () => {
                    try {
                      setGenCatLoading(true);
                      const res = await categoriesAPI.suggest();
                      setSuggested((res?.suggestions || []).map(s => ({ name: s.name, sources: s.sources })));
                    } catch (e) {
                      console.error('Suggest categories failed', e);
                      window.alert('Failed to suggest categories');
                    } finally {
                      setGenCatLoading(false);
                    }
                  }}
                >
                  {genCatLoading ? 'Generating…' : 'Generate Suggestions'}
                </button>
              </div>
              <div className="card-body">
                {suggested.length > 0 ? (
                  <>
                    <div className="mb-2 text-muted">Review and remove unwanted candidates, then create selected.</div>
                    <div className="list-group mb-3">
                      {suggested.map((s, idx) => (
                        <div key={s.name} className="list-group-item">
                          <div className="d-flex justify-content-between align-items-center">
                            <div className="fw-semibold">{s.name}</div>
                            <button className="btn btn-sm btn-outline-danger" onClick={() => setSuggested(prev => prev.filter((_, i) => i !== idx))}>Remove</button>
                          </div>
                          <div className="mt-2 small text-muted">
                            Sources: {s.sources.slice(0, 3).map(src => src.description).join('; ')}{s.sources.length > 3 ? ' ...' : ''}
                          </div>
                        </div>
                      ))}
                    </div>
                    <button
                      className="btn btn-primary"
                      onClick={async () => {
                        try {
                          const names = suggested.map(s => s.name);
                          const res = await categoriesAPI.createBatch(names);
                          const updated = await categoriesAPI.list();
                          setCategories(updated);
                          window.alert(`Created ${res?.created_count || 0} categories.`);
                          setSuggested([]);
                        } catch (e) {
                          console.error('Create batch failed', e);
                          window.alert('Failed to create categories');
                        }
                      }}
                    >
                      Create Selected
                    </button>
                  </>
                ) : (
                  <div className="text-muted">No suggestions. Click Generate to analyze recent transactions.</div>
                )}
              </div>
            </div>

            <div className="card">
              <div className="card-header">Manage Categories</div>
              <div className="card-body">
                <div className="row g-2 align-items-end mb-3">
                  <div className="col-12 col-md-6">
                    <label className="form-label">Add Category</label>
                    <div className="input-group">
                      <input
                        type="text"
                        className="form-control"
                        placeholder="e.g., Groceries"
                        value={newCategoryName}
                        onChange={(e) => setNewCategoryName(e.target.value)}
                      />
                      <button
                        type="button"
                        className="btn btn-outline-primary"
                        onClick={async () => {
                          const name = newCategoryName.trim();
                          if (!name) return;
                          try {
                            await categoriesAPI.create({ name });
                            const updated = await categoriesAPI.list();
                            setCategories(updated);
                            setNewCategoryName('');
                          } catch (e) {
                            console.error('Create category failed', e);
                            window.alert('Failed to create category');
                          }
                        }}
                      >
                        Add
                      </button>
                    </div>
                  </div>
                </div>
                <div className="list-group">
                  {categories.length > 0 ? (
                    categories.map(c => (
                      <div key={c.id} className="list-group-item d-flex justify-content-between align-items-center">
                        <span>{c.name}</span>
                        <button
                          className="btn btn-sm btn-outline-danger"
                          onClick={async () => {
                            if (!confirm(`Delete category \"${c.name}\"?`)) return;
                            try {
                              await categoriesAPI.remove(c.id);
                              const updated = await categoriesAPI.list();
                              setCategories(updated);
                            } catch (e) {
                              console.error('Delete category failed', e);
                              window.alert('Failed to delete category');
                            }
                          }}
                        >
                          Delete
                        </button>
                      </div>
                    ))
                  ) : (
                    <div className="list-group-item text-muted">No categories yet.</div>
                  )}
                </div>
              </div>
            </div>
          </div>
        )}
        {activeTab === 'transactions' && (
          <div>
            <div className="d-flex justify-content-between align-items-center mb-2">
              <h3 className="h5 mb-0">All Transactions</h3>
              <button className="btn btn-primary" onClick={() => setShowAddTransaction(!showAddTransaction)}>
                + Add Transaction
              </button>
            </div>
            {showAddTransaction && (
              <form onSubmit={handleAddTransaction} className="card card-body mb-3">
                <div className="row g-2">
                  <div className="col-12 col-md-4">
                    <input
                      type="text"
                      className="form-control"
                      placeholder="Description (e.g., Coffee)"
                      value={txDescription}
                      onChange={(e) => setTxDescription(e.target.value)}
                      disabled={addTxLoading}
                    />
                  </div>
                  <div className="col-6 col-md-2">
                    <input
                      type="text"
                      inputMode="decimal"
                      className="form-control"
                      placeholder="Amount"
                      value={txAmount}
                      onChange={(e) => setTxAmount(e.target.value)}
                      disabled={addTxLoading}
                    />
                  </div>
                  <div className="col-12 col-md-3">
                    <input
                      type="datetime-local"
                      className="form-control"
                      placeholder="Date/Time"
                      value={txDateTime}
                      onChange={(e) => setTxDateTime(e.target.value)}
                      disabled={addTxLoading}
                    />
                  </div>
                  <div className="col-12 col-md-3">
                    <input
                      type="text"
                      className="form-control"
                      placeholder="Wallet name (optional)"
                      value={txWalletName}
                      onChange={(e) => setTxWalletName(e.target.value)}
                      disabled={addTxLoading}
                    />
                  </div>
                  <div className="col-12 col-md-4">
                    <select
                      className="form-select"
                      value={txCategoryId}
                      onChange={(e) => setTxCategoryId(e.target.value)}
                      disabled={addTxLoading}
                    >
                      <option value="">Select category (optional)</option>
                      {categories.map(c => (
                        <option key={c.id} value={c.id}>{c.name}</option>
                      ))}
                    </select>
                  </div>
                </div>
                <div className="d-flex gap-2 mt-2">
                  <button type="submit" className="btn btn-success" disabled={addTxLoading}>
                    {addTxLoading ? 'Adding...' : 'Add'}
                  </button>
                  <button type="button" className="btn btn-outline-secondary" onClick={() => setShowAddTransaction(false)} disabled={addTxLoading}>
                    Cancel
                  </button>
                </div>
              </form>
            )}
            {/* Filters */}
            <div className="card card-body mb-3">
              <div className="row g-2 align-items-end">
                <div className="col-12 col-md-3">
                  <label className="form-label">Start</label>
                  <input type="date" className="form-control" value={filterStart} onChange={(e) => setFilterStart(e.target.value)} />
                </div>
                <div className="col-12 col-md-3">
                  <label className="form-label">End</label>
                  <input type="date" className="form-control" value={filterEnd} onChange={(e) => setFilterEnd(e.target.value)} />
                </div>
                <div className="col-12 col-md-3">
                  <label className="form-label">Category</label>
                  <select className="form-select" value={filterCategoryId} onChange={(e) => setFilterCategoryId(e.target.value)}>
                    <option value="">All</option>
                    {categories.map(c => (
                      <option key={c.id} value={c.id}>{c.name}</option>
                    ))}
                  </select>
                </div>
                <div className="col-12 col-md-3">
                  <label className="form-label">Search</label>
                  <input type="text" className="form-control" placeholder="Description contains..." value={filterQ} onChange={(e) => setFilterQ(e.target.value)} />
                </div>
                <div className="col-12 d-flex gap-2 mt-2">
                  <button
                    className="btn btn-outline-primary"
                    onClick={async () => {
                      const params = {
                        limit: 200,
                      };
                      if (filterStart) params.start_date = new Date(filterStart).toISOString();
                      if (filterEnd) params.end_date = new Date(filterEnd).toISOString();
                      if (filterCategoryId) params.category_id = parseInt(filterCategoryId, 10);
                      if (filterQ) params.q = filterQ;
                      const data = await expenseAPI.getTransactions(params);
                      setTransactions(data);
                    }}
                  >
                    Apply Filters
                  </button>
                  <a
                    className="btn btn-outline-secondary"
                    href={expenseAPI.exportCsvUrl({
                      limit: 1000,
                      start_date: filterStart ? new Date(filterStart).toISOString() : undefined,
                      end_date: filterEnd ? new Date(filterEnd).toISOString() : undefined,
                      category_id: filterCategoryId || undefined,
                      q: filterQ || undefined,
                    })}
                    target="_blank"
                    rel="noreferrer"
                  >
                    Export CSV
                  </a>
                </div>
              </div>
            </div>
            <div className="card">
              <div className="list-group list-group-flush">
                {transactions.map((transaction) => (
                  <div key={transaction.id} className="list-group-item">
                    <div className="d-flex justify-content-between">
                      <div>
                        <div className="fw-semibold">{transaction.description}</div>
                        <div className="text-muted small">📁 {transaction.wallet.name}</div>
                      </div>
                      <div className="text-end">
                        <div className="fw-semibold">{formatAmount(transaction.amount)}</div>
                        <div className="text-muted small">📅 {formatDate(transaction.transaction_date)}</div>
                      </div>
                    </div>
                  </div>
                ))}
                {transactions.length === 0 && (
                  <div className="list-group-item">
                    <p className="mb-1">No transactions yet.</p>
                    <p className="text-muted small mb-0">Use the Telegram bot to add expenses, e.g. <code>#acc add transaction # today # Coffee # 5.50</code></p>
                  </div>
                )}
              </div>
            </div>

            {/* Categories management moved to 'Categories' tab */}
            {/*
            <div className="card mt-3">
              <div className="card-header d-flex justify-content-between align-items-center">
                <span>Categories</span>
                <button
                  className="btn btn-sm btn-outline-success"
                  disabled={genCatLoading}
                  onClick={async () => {
                    try {
                      setGenCatLoading(true);
                      const res = await categoriesAPI.autoCategorize();
                      const updated = await categoriesAPI.list();
                      setCategories(updated);
                      const createdCount = res?.created_count || 0;
                      const names = (res?.created || []).slice(0, 10).join(', ');
                      if (createdCount > 0) {
                        window.alert(`Created ${createdCount} categories: ${names}${(res?.created || []).length > 10 ? ' ...' : ''}`);
                      }
                    } catch (e) {
                      console.error('Auto-categorize failed', e);
                      window.alert('Failed to generate categories');
                    } finally {
                      setGenCatLoading(false);
                    }
                  }}
                >
                  {genCatLoading ? 'Generating…' : 'Generate Categories'}
                </button>
              </div>
              <div className="card-body">
                <div className="row g-2 align-items-end mb-3">
                  <div className="col-12 col-md-6">
                    <label className="form-label">Add Category</label>
                    <div className="input-group">
                      <input
                        type="text"
                        className="form-control"
                        placeholder="e.g., Groceries"
                        value={newCategoryName}
                        onChange={(e) => setNewCategoryName(e.target.value)}
                      />
                      <button
                        type="button"
                        className="btn btn-outline-primary"
                        onClick={async () => {
                          const name = newCategoryName.trim();
                          if (!name) return;
                          try {
                            await categoriesAPI.create({ name });
                            const updated = await categoriesAPI.list();
                            setCategories(updated);
                            setNewCategoryName('');
                          } catch (e) {
                            console.error('Create category failed', e);
                            window.alert('Failed to create category');
                          }
                        }}
                      >
                        Add
                      </button>
                    </div>
                  </div>
                </div>
                <div className="list-group">
                  {categories.length > 0 ? (
                    categories.map(c => (
                      <div key={c.id} className="list-group-item d-flex justify-content-between align-items-center">
                        <span>{c.name}</span>
                        <button
                          className="btn btn-sm btn-outline-danger"
                          onClick={async () => {
                            if (!confirm(`Delete category "${c.name}"?`)) return;
                            try {
                              await categoriesAPI.remove(c.id);
                              const updated = await categoriesAPI.list();
                              setCategories(updated);
                            } catch (e) {
                              console.error('Delete category failed', e);
                              window.alert('Failed to delete category');
                            }
                          }}
                        >
                          Delete
                        </button>
                      </div>
                    ))
                  ) : (
                    <div className="list-group-item text-muted">No categories yet.</div>
                  )}
                </div>
              </div>
            </div>
            */}
          </div>
        )}

        {activeTab === 'wallets' && (
          <div>
            <div className="d-flex justify-content-between align-items-center mb-2">
              <h3 className="h5 mb-0">Your Wallets</h3>
              <button className="btn btn-primary" onClick={() => setShowCreateWallet(!showCreateWallet)}>
                + Create Wallet
              </button>
            </div>

            {showCreateWallet && (
              <form onSubmit={handleCreateWallet} className="card card-body mb-3">
                <div className="row g-2">
                  <div className="col-12 col-md-8">
                    <input
                      type="text"
                      className="form-control"
                      placeholder="Wallet name (e.g., Credit Card, Cash)"
                      value={newWalletName}
                      onChange={(e) => setNewWalletName(e.target.value)}
                      disabled={createWalletLoading}
                    />
                  </div>
                  <div className="col-12 col-md-4 d-flex gap-2">
                    <button type="submit" className="btn btn-success" disabled={createWalletLoading}>
                      {createWalletLoading ? 'Creating...' : 'Create'}
                    </button>
                    <button type="button" className="btn btn-outline-secondary" onClick={() => setShowCreateWallet(false)} disabled={createWalletLoading}>
                      Cancel
                    </button>
                  </div>
                </div>
              </form>
            )}

            <div className="row g-3">
              {wallets.map((wallet) => (
                <div key={wallet.id} className="col-12 col-md-6 col-lg-4">
                  <div className="card h-100">
                    <div className="card-body d-flex justify-content-between align-items-start">
                      <div>
                        <h5 className="card-title mb-1">{wallet.name}</h5>
                        <div className="text-muted small">Created: {formatDate(wallet.created_at)}</div>
                      </div>
                      {wallet.is_default && <span className="badge text-bg-primary">Default</span>}
                    </div>
                  </div>
                </div>
              ))}
              {wallets.length === 0 && (
                <div className="col-12">
                  <div className="alert alert-secondary">
                    No wallets yet. A default wallet will be created when you add your first transaction.
                  </div>
                </div>
              )}
            </div>
          </div>
        )}

        {activeTab === 'help' && (
          <div>
            <h3>🤖 Telegram Bot Commands - AI Enhanced</h3>

            <div className="card card-body mb-3">
              <h4 className="h6">Create Wallet</h4>
              <div className="d-flex flex-column gap-2">
                <code>#acc create wallet # Savings</code>
                <code>#acc create wallet # Credit Card</code>
              </div>
            </div>

            <div className="card card-body mb-3">
              <h4 className="h6">Add Transaction (AI Date Parsing)</h4>
              <div className="d-flex flex-column gap-2">
                <code>#acc add transaction # today # Coffee # 5.50</code>
                <code>#acc add transaction # last Friday # Groceries # 45.30 # Savings</code>
                <code>#acc add transaction # 3 days ago # Gas # 30.00</code>
                <code>#acc add transaction # next Monday # Dentist # 120.00</code>
              </div>
            </div>

            <div className="card card-body mb-3">
              <h4 className="h6">Get Help</h4>
              <div><code>#acc help</code></div>
            </div>

            <div className="card card-body mb-3">
              <h4 className="h6">🤖 Enhanced Date Formats (AI-Powered)</h4>
              <ul className="mb-0">
                <li><strong>Natural Language:</strong> <code>today</code>, <code>yesterday</code>, <code>tomorrow</code></li>
                <li><strong>Relative Dates:</strong> <code>3 days ago</code>, <code>2 weeks ago</code>, <code>last week</code></li>
                <li><strong>Weekday References:</strong> <code>last Friday</code>, <code>next Monday</code></li>
                <li><strong>Standard Formats:</strong> <code>YYYY-MM-DD</code>, <code>DD/MM/YYYY</code></li>
                <li><strong>Complex Expressions:</strong> <code>the day before yesterday</code>, <code>end of last month</code></li>
              </ul>
            </div>

            <div className="card card-body mb-3">
              <h4 className="h6">Additional Examples</h4>
              <div className="d-flex flex-column gap-2">
                <code>#acc add transaction # yesterday # Lunch with team # 18.75</code>
                <code>#acc add transaction # last Tuesday # Coffee # 4.75</code>
                <code>#acc add transaction # 2 weeks ago # Netflix # 15.99</code>
                <code>#acc add transaction # the day before yesterday # Dinner # 25.50</code>
              </div>
            </div>

            <div className="card card-body">
              <h4 className="h6">Notes</h4>
              <ul className="mb-0">
                <li>🤖 <strong>AI understands natural date expressions</strong></li>
                <li>If no wallet is specified, transactions go to your default wallet</li>
                <li>Use <code>#</code> to separate command parts</li>
                <li>Amounts support decimals (5.50, 12.00)</li>
                <li>Default wallet is created automatically</li>
                <li>Fallback parsing works if AI is unavailable</li>
              </ul>
            </div>
          </div>
        )}
      </div>
    </div>
    </>
  );
};

export default Expenses;
