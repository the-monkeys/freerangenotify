import React, { createContext, useContext, useState, useLayoutEffect, useCallback, useRef, ReactNode } from 'react';
import { applicationsAPI } from '../services/api';
import type { Application } from '../types';
import { useAuth } from './AuthContext';

interface AppsContextType {
  apps: Application[];
  loading: boolean;
  loadFailed: boolean;
  refreshApps: () => Promise<void>;
}

const AppsContext = createContext<AppsContextType | undefined>(undefined);

export const AppsProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const { isAuthenticated, user } = useAuth();
  const owner = isAuthenticated ? user?.user_id : undefined;
  const currentOwner = useRef<string | undefined>(undefined);
  const active = useRef<AbortController | null>(null);
  const [result, setResult] = useState<{
    owner: string;
    apps: Application[];
    loadFailed: boolean;
  } | null>(null);

  const refreshApps = useCallback(async () => {
    if (!owner || currentOwner.current !== owner) return;
    active.current?.abort();
    const request = new AbortController();
    active.current = request;
    setResult(null);
    try {
      const apps = await applicationsAPI.list(request.signal);
      if (!request.signal.aborted) {
        setResult({ owner, apps: Array.isArray(apps) ? apps : [], loadFailed: false });
      }
    } catch {
      if (!request.signal.aborted) setResult({ owner, apps: [], loadFailed: true });
    }
  }, [owner]);

  useLayoutEffect(() => {
    currentOwner.current = owner;
    if (owner) void refreshApps();
    else setResult(null);
    return () => {
      currentOwner.current = undefined;
      active.current?.abort();
    };
  }, [owner, refreshApps]);

  // Hide the previous account's rows on the first render, before effects run.
  const visible = result?.owner === owner ? result : null;
  return (
    <AppsContext.Provider value={{
      apps: visible?.apps ?? [],
      loading: !!owner && !visible,
      loadFailed: visible?.loadFailed ?? false,
      refreshApps,
    }}>
      {children}
    </AppsContext.Provider>
  );
};

export const useApps = () => {
  const context = useContext(AppsContext);
  if (context === undefined) {
    throw new Error('useApps must be used within an AppsProvider');
  }
  return context;
};
