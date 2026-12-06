import { Link } from 'react-router-dom'
import { Compass } from 'lucide-react'
import { homeForRole, useAuth } from '../auth/AuthContext'
import { Button } from '../components/ui'

export default function NotFoundPage() {
  const { user } = useAuth()
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-slate-50 px-6 text-center">
      <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-brand-50 text-brand-600">
        <Compass className="h-7 w-7" />
      </div>
      <div>
        <p className="text-sm font-semibold uppercase tracking-wide text-brand-600">404</p>
        <h1 className="mt-1 text-2xl font-semibold text-slate-900">Page not found</h1>
        <p className="mt-2 max-w-sm text-sm text-slate-500">
          The page you are looking for does not exist, or you may not have access to it.
        </p>
      </div>
      <Link to={user ? homeForRole(user.role) : '/login'}>
        <Button>Back to safety</Button>
      </Link>
    </div>
  )
}
