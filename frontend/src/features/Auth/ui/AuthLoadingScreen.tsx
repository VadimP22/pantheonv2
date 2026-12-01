import styles from './AuthLoadingScreen.module.css'

/** Полноэкранный экран загрузки на время проверки авторизации. */
export function AuthLoadingScreen() {
  return (
    <div className={styles.root}>
      <div className={styles.word}>ЗАГРУЗКА</div>
    </div>
  )
}

export default AuthLoadingScreen
