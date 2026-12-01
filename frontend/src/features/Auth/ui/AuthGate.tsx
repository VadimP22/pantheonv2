import { Navigate, Outlet } from 'react-router-dom'
import { useMe } from '../hooks/useMe.ts'
import AuthLoadingScreen from './AuthLoadingScreen.tsx'

/**
 * Гейт авторизации для защищённых маршрутов.
 * Пока идёт проверка — экран загрузки; при ошибке (в т.ч. 401) — редирект
 * на /login; при успехе — дочерние маршруты.
 */
export function AuthGate() {
  const { isPending, isError } = useMe()

  if (isPending) return <AuthLoadingScreen />
  if (isError) return <Navigate to="/login" replace />
  return <Outlet />
}

export default AuthGate
