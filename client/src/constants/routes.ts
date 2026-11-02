export const ROUTES = {
  home: '/',
  login: '/login',
  register: '/register',
  queries: '/queries',
  schemas: '/schemas',
  schemaDetail: '/schemas/:tableName',
} as const

export const schemaPath = (tableName: string) =>
  `${ROUTES.schemas}/${encodeURIComponent(tableName)}`
