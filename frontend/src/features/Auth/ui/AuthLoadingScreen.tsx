import styles from './AuthLoadingScreen.module.css'

export function AuthLoadingScreen() {
  return (
    <div className={styles.root}>
      <div className={styles.word}>ЗАГРУЗКА</div>
    </div>
  )
}

export default AuthLoadingScreen
