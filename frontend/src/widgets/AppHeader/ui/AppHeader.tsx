import { memo } from 'react'
import GlobalSearch from '../../../features/GlobalSearch/ui/GlobalSearch.tsx'
import styles from './AppHeader.module.css'

export const AppHeader = memo(function AppHeader() {
  return (
    <div className={styles.root}>
      <GlobalSearch />
    </div>
  )
})

export default AppHeader
