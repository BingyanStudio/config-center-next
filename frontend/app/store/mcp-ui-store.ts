import { create } from "zustand"

type McpUiState = {
  creatingKey: boolean
  deletingKey: boolean
  setCreatingKey: (open: boolean) => void
  setDeletingKey: (pending: boolean) => void
}

export const useMcpUiStore = create<McpUiState>((set) => ({
  creatingKey: false,
  deletingKey: false,
  setCreatingKey: (creatingKey) => set({ creatingKey }),
  setDeletingKey: (deletingKey) => set({ deletingKey }),
}))
