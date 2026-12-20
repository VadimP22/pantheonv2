import type { ReactNode } from 'react'
import styles from './SearchKeycap.module.css'

export interface SearchKeycapProps {
  label?: string
  children?: ReactNode
  className?: string
  width?: number
  height?: number
  fontSize?: number
  variant?: 'default' | 'light'
  ariaHidden?: boolean
}

export function SearchKeycap({
  label,
  children,
  className,
  width = 48,
  height = 26,
  fontSize = 10,
  variant = 'default',
  ariaHidden = true,
}: SearchKeycapProps) {
  const variantClass = variant === 'light' ? styles.light : ''
  const content = children !== undefined ? children : label

  return (
    <span
      className={[styles.root, variantClass, className ?? ''].join(' ').trim()}
      style={{ width, height, fontSize }}
      aria-hidden={ariaHidden}
    >
      {content}
    </span>
  )
}

export default SearchKeycap
