import type {} from 'react'
import styles from './TabSelector.module.css'

export type TabSelectorTab = {
  label: string
  value: string
  count?: number | string
}

export type TabSelectorProps = {
  tabs: TabSelectorTab[]
  value: string
  onChange: (value: string) => void
}

export function TabSelector({ tabs, value, onChange }: TabSelectorProps) {
  return (
    <div className={styles.root}>
      {tabs.map((tab) => {
        const active = tab.value === value
        return (
          <button
            key={tab.value}
            type="button"
            className={active ? `${styles.tab} ${styles.active}` : styles.tab}
            aria-pressed={active}
            onClick={() => onChange(tab.value)}
          >
            <span className={styles.label}>{tab.label}</span>
            {tab.count !== undefined && (
              <span className={styles.count}>{tab.count}</span>
            )}
          </button>
        )
      })}
    </div>
  )
}

export default TabSelector