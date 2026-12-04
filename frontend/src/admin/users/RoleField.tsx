import { useId } from 'react'
import { Controller, type FieldValues, type Path } from 'react-hook-form'

import type { FieldProps } from '@/components/common/FormFields'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
} from '@/components/ui/field'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { UserRole } from '@/lib/identity'

import { rolleLabel } from './UserRolle'

const ROLLE_BESCHREIBUNG: Record<UserRole, string> = {
  [UserRole.ADMIN]: 'Administratoren können alle Funktionen nutzen.',
  [UserRole.SERVICELEITUNG]:
    'Serviceleitung kann bestellen, kassieren und stornieren.',
  [UserRole.SERVICE]: 'Servicekräfte können bestellen, liefern und kassieren.',
}

export function RoleField<AllFormFields extends FieldValues>({
  form,
  placeholder,
  disabled,
}: FieldProps<{ role: UserRole } & AllFormFields> & { disabled?: boolean }) {
  const id = useId()
  return (
    <Controller
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- react-hook-form cannot narrow a field name of the generic form
      name={'role' as Path<{ role: UserRole } & AllFormFields>}
      control={form.control}
      render={({ field, fieldState }) => (
        <Field data-invalid={fieldState.invalid} className="gap-1">
          <FieldLabel htmlFor={id}>Rolle</FieldLabel>
          {field.value && (
            <FieldDescription>
              {ROLLE_BESCHREIBUNG[field.value]}
            </FieldDescription>
          )}
          <Select
            name={field.name}
            value={field.value}
            onValueChange={field.onChange}
            disabled={disabled}
          >
            <SelectTrigger id={id} aria-invalid={fieldState.invalid}>
              <SelectValue placeholder={placeholder ?? 'Auswählen'} />
            </SelectTrigger>
            <SelectContent>
              {Object.values(UserRole).map((rolle) => (
                <SelectItem key={rolle} value={rolle}>
                  {rolleLabel[rolle]}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          {fieldState.invalid && <FieldError errors={[fieldState.error]} />}
        </Field>
      )}
    />
  )
}
