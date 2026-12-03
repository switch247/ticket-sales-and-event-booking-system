const ACCESS_TOKEN_KEY = "ticketflow.access_token"

let memoryToken: string | null = null

export function getAccessToken(): string | null {
  if (memoryToken) return memoryToken
  if (typeof window === "undefined") return null
  memoryToken = window.localStorage.getItem(ACCESS_TOKEN_KEY)
  return memoryToken
}

export function setAccessToken(token: string) {
  memoryToken = token
  if (typeof window !== "undefined") {
    window.localStorage.setItem(ACCESS_TOKEN_KEY, token)
  }
}

export function clearAccessToken() {
  memoryToken = null
  if (typeof window !== "undefined") {
    window.localStorage.removeItem(ACCESS_TOKEN_KEY)
  }
}
