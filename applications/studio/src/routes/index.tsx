import React from 'react';
import App from '../App';

export const APP_ROUTES = [
  { path: '/', label: 'Studio Console', element: App },
] as const;

export const AppRoutes: React.FC = () => {
  return <App />;
};
