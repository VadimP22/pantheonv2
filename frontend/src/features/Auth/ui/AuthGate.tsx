import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { LOGIN_PATH } from '../lib/loginRedirect.ts'
import { useMe } from '../hooks/useMe.ts'
import AuthLoadingScreen from './AuthLoadingScreen.tsx'

export function AuthGate() {
  const { isPending, isError } = useMe()
  const location = useLocation()

  if (isPending) return <AuthLoadingScreen />
  if (isError) {
    const from = `${location.pathname}${location.search}${location.hash}`
    return <Navigate to={LOGIN_PATH} replace state={{ from }} />
  }
  return <Outlet />
}

export default AuthGate
