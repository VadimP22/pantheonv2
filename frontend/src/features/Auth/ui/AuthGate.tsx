import { Navigate, Outlet } from 'react-router-dom'
import { useMe } from '../hooks/useMe.ts'
import AuthLoadingScreen from './AuthLoadingScreen.tsx'

export function AuthGate() {
  const { isPending, isError } = useMe()

  if (isPending) return <AuthLoadingScreen />
  if (isError) return <Navigate to="/login" replace />
  return <Outlet />
}

export default AuthGate
