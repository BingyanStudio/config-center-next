import { create } from "zustand"

export const ADMIN_TOKEN_KEY = "admin-token"

function readToken(): string | null {
  if (typeof window === "undefined") return null
  return localStorage.getItem(ADMIN_TOKEN_KEY)
}

type AuthState = {
  adminToken: string | null
  hydrated: boolean
  hydrateFromStorage: () => void
  setAdminToken: (token: string) => void
  clearAdminToken: () => void
}


export const useAuthStore = create<AuthState>((set) => ({
  adminToken: null,
  hydrated: false,
  hydrateFromStorage: () => {
    set({ adminToken: readToken(), hydrated: true })
  },
  setAdminToken: (token) => {
    localStorage.setItem(ADMIN_TOKEN_KEY, token)
    set({ adminToken: token, hydrated: true })
  },
  clearAdminToken: () => {
    localStorage.removeItem(ADMIN_TOKEN_KEY)
    set({ adminToken: null, hydrated: true })
  },
}))
