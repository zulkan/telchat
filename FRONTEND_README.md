# Frontend Guide

This document describes the React/Vite frontend located in `fe/`.

## Purpose

The frontend provides authenticated UI flows for:

- Registration and phone verification
- Passwordless login
- Expense and dashboard views

## Stack

- React
- Vite
- React Router
- Axios
- Context API (auth state)

## Structure

```text
fe/src/main.jsx            App bootstrap
fe/src/App.jsx             Route container
fe/src/pages/              Route-level pages
fe/src/components/         Reusable UI components
fe/src/context/            Shared state/providers
fe/src/services/api.js     Backend API client
fe/src/assets/             Static assets
```

## Local Development

```bash
cd fe
npm install
npm run dev
```

Default dev URL: `http://localhost:5173`

## Build and Lint

```bash
cd fe
npm run lint
npm run build
npm run preview
```

## Backend Dependency

The frontend expects the backend API to be reachable (typically `http://localhost:8000`).
If needed, update API base URL handling in `fe/src/services/api.js`.
