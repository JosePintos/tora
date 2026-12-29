import { errorMessage } from '../api/graphql'
import { Button } from '../components/Button'
import fields from '../components/Field.module.css'
import styles from './LoadError.module.css'

// LoadError says what couldn't be loaded, with a button to try again.
export function LoadError({ title, error, onRetry }: { title: string; error: Error; onRetry: () => void }) {
  return (
    <div role="alert" className={styles.loadError}>
      <p className={fields.error}>
        {title}: {errorMessage(error)}
      </p>
      <Button onClick={onRetry}>Try again</Button>
    </div>
  )
}
