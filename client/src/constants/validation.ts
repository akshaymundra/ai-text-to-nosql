// Mirrors server/internal/types: workspace_name tag and RegisterRequest password rules (bcrypt reads 72 bytes).
export const WORKSPACE_NAME_PATTERN = /^[A-Za-z0-9][A-Za-z0-9-]{2,62}$/
export const PASSWORD_MIN_CHARS = 8
export const PASSWORD_MAX_BYTES = 72
export const LOCAL_HOSTS = ['localhost', '127.0.0.1', '[::1]'] as const
