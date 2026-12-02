import { useState } from 'react'
import type { FormEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppThemeSwitcher from '../../../features/theme/ui/AppThemeSwitcher.tsx'
import { useLogin } from '../hooks/useLogin.ts'
import styles from './LoginPage.module.css'

/**
 * Страница входа в Pantheon.
 * Полноэкранная форма входа: никнейм, пароль, «Запомнить меня».
 */
export function LoginPage() {
  const [nickname, setNickname] = useState('')
  const [password, setPassword] = useState('')
  const [remember, setRemember] = useState(false)
  const loginMutation = useLogin()

  const handleSubmit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    loginMutation.mutate({ nickname, password, remember })
  }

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
            <form className={styles.form} onSubmit={handleSubmit}>
              <AppTextInput type="text" placeholder="Никнейм" value={nickname} onChange={(e) => setNickname(e.target.value)} className={styles.fieldInput} />
              <AppTextInput type="password" placeholder="Пароль" value={password} onChange={(e) => setPassword(e.target.value)} className={styles.fieldInput} />
              <label className={styles.remember}><input type="checkbox" checked={remember} onChange={(e) => setRemember(e.target.checked)} /> Запомнить меня</label>
              {loginMutation.error && <div className={styles.error}>{loginMutation.error.message}</div>}
              <AppButton primary type="submit" className={styles.fieldButton} disabled={loginMutation.isPending}>Войти в Pantheon →</AppButton>
            </form>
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
