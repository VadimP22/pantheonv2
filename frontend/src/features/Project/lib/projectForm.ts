export interface ProjectFormValues {
  name: string
  description: string
  iconId: string
  priority: string
}

export interface ProjectFormErrors {
  name?: string
  iconId?: string
  priority?: string
}

export const PROJECT_FORM_FIELD_ORDER = ['name', 'iconId', 'priority'] as const

export function validateProjectForm(fields: ProjectFormValues): ProjectFormErrors {
  const errors: ProjectFormErrors = {}
  if (fields.name.trim() === '') errors.name = 'Название проекта не может быть пустым'
  if (fields.iconId.trim() === '') errors.iconId = 'Укажите иконку'
  if (!['1', '2', '3'].includes(fields.priority)) errors.priority = 'Выберите приоритет'
  return errors
}

export function firstInvalidFormField(
  errors: ProjectFormErrors,
): keyof ProjectFormErrors | null {
  return PROJECT_FORM_FIELD_ORDER.find((field) => errors[field] != null) ?? null
}
