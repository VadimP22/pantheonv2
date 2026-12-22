export const taskLinkProjectKey = (scope: string, projectId: number) =>
  ['projects', 'taskLink', scope, projectId] as const

export const taskLinkTasksKey = (
  scope: string,
  taskId: number,
  projectId: number,
) => ['tasks', 'taskLink', scope, taskId, projectId, 'allPages'] as const
