declare module 'virtual:minecraft-icons' {
  import type { IconDefinition } from '@imumd/mcicons/svg'

  export const iconBucketByName: Record<string, number>
  export function loadIconBucket(id: number): Promise<Record<string, IconDefinition>>
}
