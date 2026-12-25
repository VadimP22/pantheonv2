import { useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppThemeSwitcher from '../../../features/theme/ui/AppThemeSwitcher.tsx'
import AuthLoadingScreen from '../../../features/Auth/ui/AuthLoadingScreen.tsx'
import { useMe } from '../../../features/Auth/hooks/useMe.ts'
import { resolveLoginRedirectTarget } from '../../../features/Auth/lib/loginRedirect.ts'
import { useDocumentTitle } from '../../../shared/lib/documentTitle.ts'
import { useLogin } from '../hooks/useLogin.ts'
import styles from './LoginPage.module.css'

function LoginForm() {
  const [nickname, setNickname] = useState('')
  const [password, setPassword] = useState('')
  const [remember, setRemember] = useState(false)
  const loginMutation = useLogin()
  const formRef = useRef<HTMLFormElement>(null)
  const submittedRef = useRef({ nickname: '', password: '' })
  const hasError = loginMutation.isError
  const errorMessage = hasError ? loginMutation.error.message : null

  useEffect(() => {
    if (!loginMutation.isError) return
    const form = formRef.current
    if (form == null) return
    const targetName = submittedRef.current.nickname.trim() === '' ? 'nickname' : 'password'
    const input = form.querySelector<HTMLInputElement>(`input[name="${targetName}"]`)
    if (input != null) {
      input.focus()
      return
    }
    form.querySelector<HTMLElement>('[role="alert"]')?.focus()
  }, [loginMutation.isError, loginMutation.submittedAt])

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    submittedRef.current = { nickname, password }
    if (loginMutation.isError) loginMutation.reset()
    loginMutation.mutate({ nickname, password, remember })
  }

  const handleNicknameChange = (value: string) => {
    setNickname(value)
    if (loginMutation.isError) loginMutation.reset()
  }

  const handlePasswordChange = (value: string) => {
    setPassword(value)
    if (loginMutation.isError) loginMutation.reset()
  }

  return (
    <form ref={formRef} className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.field}>
        <label className={styles.fieldLabel} htmlFor="login-nickname">
          Никнейм
        </label>
        <AppTextInput
          id="login-nickname"
          name="nickname"
          type="text"
          placeholder="Никнейм"
          autoComplete="username"
          value={nickname}
          onChange={(e) => handleNicknameChange(e.target.value)}
          className={styles.fieldInput}
          aria-invalid={hasError || undefined}
          aria-describedby={hasError ? 'login-error' : undefined}
        />
      </div>
      <div className={styles.field}>
        <label className={styles.fieldLabel} htmlFor="login-password">
          Пароль
        </label>
        <AppTextInput
          id="login-password"
          name="password"
          type="password"
          placeholder="Пароль"
          autoComplete="current-password"
          value={password}
          onChange={(e) => handlePasswordChange(e.target.value)}
          className={styles.fieldInput}
          aria-invalid={hasError || undefined}
          aria-describedby={hasError ? 'login-error' : undefined}
        />
      </div>
      <label className={styles.remember}>
        <input
          id="login-remember"
          name="remember"
          type="checkbox"
          checked={remember}
          onChange={(e) => setRemember(e.target.checked)}
        />{' '}
        Запомнить меня
      </label>
      <div className={styles.errorSlot}>
        {errorMessage != null && (
          <div
            id="login-error"
            role="alert"
            aria-live="assertive"
            tabIndex={-1}
            className={styles.error}
          >
            {errorMessage}
          </div>
        )}
      </div>
      <AppButton
        primary
        type="submit"
        className={styles.fieldButton}
        disabled={loginMutation.isPending}
      >
        Войти в Pantheon →
      </AppButton>
    </form>
  )
}

export function LoginPage() {
  useDocumentTitle('Вход')
  const { isPending, isError } = useMe()
  const location = useLocation()
  const target = resolveLoginRedirectTarget(location.state, location.search)

  if (isPending) return <AuthLoadingScreen />
  if (!isError) return <Navigate to={target} replace />

  return (
    <div className={styles.root}>
      <div className={styles.themeSwitcher}>
        <AppThemeSwitcher />
      </div>
      <div className={styles.columns}>
        <div className={styles.headline}>
          <div className={styles.brand}>PANTHEON</div>
          <div className={styles.sub}>ШТАБ ВАШЕГО КЛАНА</div>
          <div className={styles.tagline}>Общий мир. / Большие планы. / Ваш Pantheon.</div>
          <div className={styles.support}>Стройте, собирайте, исследуйте. / А мы сохраним каждый план и каждый вклад.</div>
        </div>
        <div className={styles.card}>
          <div className={styles.cardBevelTop} />
          <div className={styles.cardBody}>
            <div className={styles.welcome}>ДОБРО ПОЖАЛОВАТЬ ДОМОЙ</div>
            <div className={styles.enter}>Войти в штаб</div>
            <div className={styles.hint}>Ваш клан уже что-то задумал.</div>
            <LoginForm />
            <div className={styles.footerNote}>Нет аккаунта? Обратитесь к лидеру клана. / Участников добавляет администратор.</div>
          </div>
          <div className={styles.cardBevelBottom} />
        </div>
      </div>
      <div className={styles.bottomBar}>
        <span>PANTHEON  /  CLAN MANAGEMENT</span>
        <span>RU  /  EN</span>
      </div>
    </div>
  )
}

export default LoginPage
