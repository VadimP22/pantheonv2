import { useCallback, useEffect, useRef } from 'react'
import ItemPicker from '../../itemCompletions/ui/ItemPicker.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import styles from './ProjectIconField.module.css'

export interface ProjectIconFieldProps {
  id: string
  value: string
  error?: string
  onChange: (value: string) => void
}

export function ProjectIconField({ id, value, error, onChange }: ProjectIconFieldProps) {
  const rootRef = useRef<HTMLDivElement>(null)
  const inputId = `${id}-input`
  const errorId = `${id}-error`
  const hasError = error != null && error !== ''

  useEffect(() => {
    const input = rootRef.current?.querySelector('input')
    if (input == null) return
    input.id = inputId
    if (hasError) {
      input.setAttribute('aria-invalid', 'true')
      input.setAttribute('aria-describedby', errorId)
    } else {
      input.removeAttribute('aria-invalid')
      input.removeAttribute('aria-describedby')
    }
  }, [errorId, hasError, inputId])

  const handleChange = useCallback((next: string | null) => onChange(next ?? ''), [onChange])

  return (
    <div className={styles.field}>
      <label className={styles.label} htmlFor={inputId}>{'Иконка'}</label>
      <div ref={rootRef}>
        <ItemPicker
          value={value || null}
          onChange={handleChange}
          placeholder="minecraft:iron"
        />
      </div>
      {hasError && (
        <AppText id={errorId} className={styles.error} role="alert">{error}</AppText>
      )}
    </div>
  )
}

export default ProjectIconField
