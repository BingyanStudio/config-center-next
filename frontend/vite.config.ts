import { reactRouter } from "@react-router/dev/vite"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig, loadEnv } from "vite"
import tsconfigPaths from "vite-tsconfig-paths"

export default defineConfig(({ mode }) => {
  const { DEV_API_ORIGIN } = loadEnv(mode, process.cwd(), "DEV_")
  const target =
    DEV_API_ORIGIN?.trim().replace(/\/+$/, "") || "http://localhost:8080"

  return {
    plugins: [tailwindcss(), reactRouter(), tsconfigPaths()],
    server: {
      proxy: {
        "^/api(?:/|\\?|$)": {
          target,
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api(?=\/|\?|$)/, "") || "/",
        },
        "^/mcp(?:\\?|$)": {
          target,
          changeOrigin: true,
        },
      },
    },
  }
})
