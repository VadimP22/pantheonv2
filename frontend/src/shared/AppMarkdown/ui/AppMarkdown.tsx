import Markdown from 'react-markdown'
import styles from './AppMarkdown.module.css'

export interface AppMarkdownProps {
  content: string
  className?: string
}

export function AppMarkdown({ content, className }: AppMarkdownProps) {
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  return (
    <div className={rootClassName}>
      <Markdown>{content}</Markdown>
    </div>
  )
}

export default AppMarkdown
