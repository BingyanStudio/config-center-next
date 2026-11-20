import { type RouteConfig, index, layout, route } from "@react-router/dev/routes"

export default [
  route("oauth", "routes/oauth.tsx"),
  route("login", "routes/login.tsx"),
  layout("routes/_protected.tsx", [
    index("routes/home.tsx"),
    route("keys", "routes/keys.tsx"),
    route(":appName", "routes/$appName.tsx"),
    route(":appName/schemas", "routes/$appName.schemas.tsx"),
    route(":appName/client", "routes/$appName.client.tsx"),
    route(":appName/:version", "routes/$appName.$version.tsx"),
  ]),
] satisfies RouteConfig
