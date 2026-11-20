import { create } from "zustand"

/** 与 Tailwind `md`（768px）一致：桌面端侧栏用宽度折叠，移动端用抽屉 */
export const SIDEBAR_MD_UP_MEDIA_QUERY = "(min-width: 768px)" as const

type SidebarState = {
  openSidebar: boolean
  setOpenSidebar: (open: boolean) => void
}

/** 响应式布局：侧栏展开/收起（移动端抽屉 + 桌面端宽度） */
export const useSidebarStore = create<SidebarState>((set) => ({
  openSidebar: false,
  setOpenSidebar: (open) => set({ openSidebar: open }),
}))

/** 仅在窄屏关闭抽屉；桌面端 match 到 md 及以上时不改状态 */
export function closeSidebarIfMobile(): void {
  if (typeof window === "undefined") return
  if (!window.matchMedia(SIDEBAR_MD_UP_MEDIA_QUERY).matches) {
    useSidebarStore.getState().setOpenSidebar(false)
  }
}

/** 登录成功后展开侧栏（桌面宽度 / 移动抽屉） */
export function openSidebarAfterLogin(): void {
  useSidebarStore.getState().setOpenSidebar(true)
}
