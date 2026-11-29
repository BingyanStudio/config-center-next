type BrandPalette = {
  background: string
  foreground: string
}

type BrandConfig = {
  name: string
  logo: string
  favicon: string
  color: string
  primary: {
    light: BrandPalette
    dark: BrandPalette
  }
  header: {
    showLogo: boolean
    showName: boolean
    logoWidth: string
    logoHeight: string
    logoFit: "contain" | "cover" | "fill" | "none" | "scale-down"
  }
}

export const branding = {
  name: "配置中心",
  logo: "/static/by.webp",
  favicon: "/favicon.ico",
  color: "#f5ac3d",
  primary: {
    light: {
      background: "color-mix(in srgb, var(--brand) 60%, black)",
      foreground: "#ffffff",
    },
    dark: { background: "var(--brand)", foreground: "#241b0e" },
  },
  header: {
    showLogo: true,
    showName: true,
    logoWidth: "1.5rem",
    logoHeight: "1.5rem",
    logoFit: "contain",
  },
} satisfies BrandConfig

export function pageTitle(...parts: (string | undefined)[]) {
  return [branding.name, ...parts.filter(Boolean)].join(" / ")
}
