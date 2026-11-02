import { ENDPOINTS } from '@/constants/api'
import { apiRequest } from '@/lib/api-client'
import type { LoginRequest, RegisterRequest, TokenResponse } from '@/types/api'

export function login(body: LoginRequest) {
  return apiRequest<TokenResponse>(ENDPOINTS.login, { method: 'POST', body })
}

export function register(body: RegisterRequest) {
  return apiRequest<TokenResponse>(ENDPOINTS.register, { method: 'POST', body })
}
