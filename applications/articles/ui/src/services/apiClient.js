import axios from 'axios';
import { API_BASE } from '../constants';

export const apiClient = axios.create({
  baseURL: API_BASE,
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json',
  },
});

export { API_BASE };
