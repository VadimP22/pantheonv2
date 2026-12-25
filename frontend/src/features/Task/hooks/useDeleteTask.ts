import { useMutation, useQueryClient } from '@tanstack/react-query'
import { deleteTask } from '../../../shared/api/tasks.ts'
import { globalSearchKeys, projectKeys, taskKeys } from '../../../shared/api/keys.ts'

export function useDeleteTask() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => deleteTask(id),
    onSuccess: (_data, id) => {
      void queryClient.invalidateQueries({ queryKey: taskKeys.detail(id) })
      void queryClient.invalidateQueries({ queryKey: taskKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.allPages() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: taskKeys.editProject() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.lists() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.details() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.taskLink() })
      void queryClient.invalidateQueries({ queryKey: projectKeys.editPage() })
      void queryClient.invalidateQueries({ queryKey: globalSearchKeys.all })
    },
  })
}
