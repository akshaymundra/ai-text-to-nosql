export const ROUTES = {
  home: '/',
  login: '/login',
  register: '/register',
  queries: '/queries',
  queryDetail: '/queries/:queryId',
  schemas: '/schemas',
  schemaDetail: '/schemas/:tableName',
} as const

export const queryPath = (queryId: string) => `${ROUTES.queries}/${encodeURIComponent(queryId)}`

export const schemaPath = (tableName: string) =>
  `${ROUTES.schemas}/${encodeURIComponent(tableName)}`
