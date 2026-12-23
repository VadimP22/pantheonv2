import { memo } from 'react'
import styles from './AuthLoadingScreen.module.css'

export const AuthLoadingScreen = memo(function AuthLoadingScreen() {
  return (
    <div className={styles.root}>
      <div className={styles.word}>ЗАГРУЗКА</div>
    </div>
  )
})

export default AuthLoadingScreen
