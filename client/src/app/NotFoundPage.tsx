import { Link } from 'react-router'
import { EmptyState } from '@/components/ui/EmptyState'
import { ROUTES } from '@/constants/routes'

export function NotFoundPage() {
  return (
    <div className="mx-auto max-w-xl py-16">
      <EmptyState
        title="Page not found"
        description="The page you are looking for does not exist."
        action={
          <Link to={ROUTES.home} className="font-medium text-primary hover:underline">
            Go home
          </Link>
        }
      />
    </div>
  )
}
