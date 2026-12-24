import { useState, useCallback } from 'react';

export function useToast() {
  const [message, setMessage] = useState('');
  const showToast = useCallback((msg) => setMessage(msg), []);
  const clearToast = useCallback(() => setMessage(''), []);
  return { message, showToast, clearToast };
}
