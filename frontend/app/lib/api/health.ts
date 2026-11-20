function CheckHealth() {
  return fetch("/api/health").then((res) => res.text())
}

export default CheckHealth
