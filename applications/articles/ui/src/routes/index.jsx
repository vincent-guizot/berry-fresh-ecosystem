import React from 'react';
import App from '../App';

export const APP_ROUTES = [
  { path: '/', label: 'Articles Hub', element: App },
];

export function AppRoutes() {
  return <App />;
}
