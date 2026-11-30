import type { ReactNode } from 'react';
import type { FieldError as HookFieldError } from 'react-hook-form';

import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';

interface FormFieldProps {
  id: string;
  label: string;
  error?: HookFieldError;
  description?: ReactNode;
  children: ReactNode;
}

export function FormField({ id, label, error, description, children }: FormFieldProps) {
  return (
    <Field data-invalid={!!error}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      {children}
      {description && !error && <FieldDescription>{description}</FieldDescription>}
      <FieldError errors={[error]} />
    </Field>
  );
}
