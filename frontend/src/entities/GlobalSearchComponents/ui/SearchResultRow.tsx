import { AppMinecraftIcon } from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import styles from './SearchResultRow.module.css'

export interface SearchResultRowProps {
  id?: string
  kind: string
  icon: string
  name: string
  description: string
  badge?: string
  meta?: string
  selected?: boolean
  onSelect?: () => void
  onOpen?: () => void
}

export function SearchResultRow({
  id,
  kind,
  icon,
  name,
  description,
  badge,
  meta,
  selected = false,
  onSelect,
  onOpen,
}: SearchResultRowProps) {
  const badgeText = badge?.trim() ? badge : undefined
  const metaText = meta?.trim() ? meta : undefined

  let rightContent = null
  if (badgeText != null) {
    rightContent = <span className={styles.badge}>{badgeText}</span>
  } else if (metaText != null) {
    rightContent = <span className={styles.meta}>{metaText}</span>
  }

  const activate = () => {
    onSelect?.()
    onOpen?.()
  }

  const rootClassName = selected ? `${styles.root} ${styles.selected}` : styles.root

  return (
    <div
      id={id}
      className={rootClassName}
      data-kind={kind}
      role="option"
      aria-selected={selected}
      tabIndex={-1}
      onClick={activate}
    >
      {selected ? <span className={styles.marker} aria-hidden="true" /> : null}
      <div className={styles.slot}>
        <span className={`${styles.edge} ${styles.edgeTop}`} aria-hidden="true" />
        <span className={`${styles.edge} ${styles.edgeBottom}`} aria-hidden="true" />
        <span className={styles.sprite}>
          <AppMinecraftIcon name={icon} size={28} />
        </span>
      </div>
      <div className={styles.text}>
        <span className={styles.title}>{name}</span>
        <span className={styles.description}>{description}</span>
      </div>
      <div className={styles.rightSlot}>{rightContent}</div>
      <span className={styles.action} aria-hidden="true">{'↵'}</span>
    </div>
  )
}

export default SearchResultRow
