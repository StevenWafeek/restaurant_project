"use client";

import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useSyncExternalStore,
} from "react";
import { apiRequest, type UserRole } from "@/lib/api";

interface AuthContextValue {
  token: string | null;
  role: UserRole | null;
  ready: boolean;
  signIn: (email: string, password: string) => Promise<UserRole>;
  signOut: () => void;
}

interface LoginResponse {
  token: string;
  role: UserRole;
}

const AuthContext = createContext<AuthContextValue | null>(null);

function getSnapshot() {
  if (typeof window === "undefined") return "[]";
  return JSON.stringify([
    sessionStorage.getItem("restaurant-token"),
    sessionStorage.getItem("restaurant-role"),
  ]);
}

function getServerSnapshot() {
  return null;
}

function subscribe(onChange: () => void) {
  window.addEventListener("storage", onChange);
  window.addEventListener("restaurant-auth-change", onChange);
  return () => {
    window.removeEventListener("storage", onChange);
    window.removeEventListener("restaurant-auth-change", onChange);
  };
}

function notifyAuthChange() {
  window.dispatchEvent(new Event("restaurant-auth-change"));
}

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const snapshot = useSyncExternalStore(
    subscribe,
    getSnapshot,
    getServerSnapshot,
  );
  const [savedToken, savedRole] =
    snapshot === null ? [null, null] : (JSON.parse(snapshot) as [string | null, string | null]);
  const token = savedToken;
  const role: UserRole | null =
    savedRole === "user" || savedRole === "admin" ? savedRole : null;
  const ready = snapshot !== null;

  const signIn = useCallback(async (email: string, password: string) => {
    const result = await apiRequest<LoginResponse>("/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
    if (
      !result.token ||
      (result.role !== "user" && result.role !== "admin")
    ) {
      throw new Error("The server returned an invalid login response.");
    }

    sessionStorage.setItem("restaurant-token", result.token);
    sessionStorage.setItem("restaurant-role", result.role);
    notifyAuthChange();
    return result.role;
  }, []);

  const signOut = useCallback(() => {
    sessionStorage.removeItem("restaurant-token");
    sessionStorage.removeItem("restaurant-role");
    notifyAuthChange();
  }, []);

  const value = useMemo(
    () => ({ token, role, ready, signIn, signOut }),
    [token, role, ready, signIn, signOut],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within AuthProvider.");
  }
  return context;
}
