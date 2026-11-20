export type UserApiKey = {
  id: number
  name: string
  created_at: string
}

export type CreatedUserApiKey = UserApiKey & {
  key: string
}
