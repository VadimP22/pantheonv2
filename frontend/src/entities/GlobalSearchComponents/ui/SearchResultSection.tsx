import SearchResultRow from './SearchResultRow.tsx'
import styles from './SearchResultSection.module.css'

export interface SearchResultItem {
  kind: string
  icon: string
  name: string
  description: string
  badge?: string
  meta?: string
}

export interface SearchResultSectionProps {
  title: string
  count: number
  items: SearchResultItem[]
  activeIndex?: number | null
  onSelect?: (index: number) => void
  onOpen?: (index: number) => void
}

export function SearchResultSection({
  title,
  count,
  items,
  activeIndex,
  onSelect,
  onOpen,
}: SearchResultSectionProps) {
  return (
    <section className={styles.root} aria-label={title}>
      <div className={styles.header}>
        <span className={styles.title}>{title}</span>
        <span className={styles.count}>{count}</span>
        <div className={styles.divider} aria-hidden="true" />
      </div>
      <div className={styles.list}>
        {items.map((item, index) => (
          <SearchResultRow
            key={index}
            kind={item.kind}
            icon={item.icon}
            name={item.name}
            description={item.description}
            badge={item.badge}
            meta={item.meta}
            selected={index === activeIndex}
            onSelect={() => onSelect?.(index)}
            onOpen={() => onOpen?.(index)}
          />
        ))}
      </div>
    </section>
  )
}

export default SearchResultSection
