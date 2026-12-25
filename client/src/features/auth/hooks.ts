import { useMutation } from '@tanstack/react-query'
import type { LoginRequest, RegisterRequest } from '@/types/api'
import { login, register } from './api'
import { useAuth } from './AuthContext'

export function useLogin() {
  const { signIn } = useAuth()
  return useMutation({
    mutationFn: login,
    onSuccess: (token, request: LoginRequest) => signIn(token, request.name),
  })
}

export function useRegister() {
  const { signIn } = useAuth()
  return useMutation({
    mutationFn: register,
    onSuccess: (token, request: RegisterRequest) => signIn(token, request.name),
  })
}
