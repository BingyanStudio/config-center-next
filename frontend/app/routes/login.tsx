import { replace } from "react-router"

export function clientLoader() {
  return replace("/oauth")
}

export default function LoginRedirect() {
  return null
}
