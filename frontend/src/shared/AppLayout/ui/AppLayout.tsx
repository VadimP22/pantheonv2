import { useEffect, useRef } from 'react'
import type { ReactNode } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { formatDocumentTitle, getRouteTitle } from '../../lib/documentTitle.ts'
import styles from './AppLayout.module.css'

export interface AppLayoutProps {
  sidebar?: ReactNode
  header?: ReactNode
  className?: string
}

export function AppLayout({ sidebar, header, className }: AppLayoutProps) {
  const { pathname } = useLocation()
  const routeTitle = getRouteTitle(pathname)
  const mainRef = useRef<HTMLElement>(null)
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  useEffect(() => {
    document.title = formatDocumentTitle(routeTitle)
    const main = mainRef.current
    if (!main) return
    const sync = () => {
      const heading = main.querySelector('h1')?.textContent?.trim() ?? ''
      document.title = formatDocumentTitle(heading || routeTitle)
    }
    sync()
    const observer = new MutationObserver(sync)
    observer.observe(main, { childList: true, subtree: true, characterData: true })
    return () => observer.disconnect()
  }, [pathname, routeTitle])

  return (
    <div className={rootClassName}>
      {sidebar != null && <aside className={styles.sidebar}>{sidebar}</aside>}
      <div className={styles.mainPane}>
        {header != null && <header className={styles.header}>{header}</header>}
        <main ref={mainRef} className={styles.content}>
          <Outlet />
        </main>
      </div>
    </div>
  )
}

export default AppLayout
