export const MCP_PATH = "/mcp"

export function getMcpUrl(origin: string): string {
  return new URL(MCP_PATH, origin).href
}
