import React from 'react';
import {
  type Path,
  Controller,
  type Control,
  type FieldError,
  type FieldValues,
  type ControllerProps,
} from 'react-hook-form';

import { cn } from '@/shared/lib/utils';

import ErrorsFormAlert from './ErrorsFormAlert';

type FormInputProps<
  TFieldValues extends FieldValues,
  C extends React.ElementType,
> = {
  component: C;
  error?: FieldError;
  name: Path<TFieldValues>;
  control: Control<TFieldValues>;
  props: React.ComponentPropsWithoutRef<C>;
} & Partial<
  Omit<
    ControllerProps<TFieldValues, Path<TFieldValues>>,
    'name' | 'render' | 'control'
  >
>;

export const FormInput = <
  TFieldValues extends FieldValues,
  C extends React.ElementType,
>({
  name,
  props,
  error,
  control,
  component,
  ...controllerProps
}: FormInputProps<TFieldValues, C>) => {
  return (
    <div className={cn('flex flex-col gap-2 w-full')}>
      <Controller
        {...controllerProps}
        name={name}
        control={control}
        render={({ field }) =>
          React.createElement(component, {
            ...field,
            ...props,
            className: cn(
              'w-full px-4 py-3 rounded-lg border border-gray-300 focus:border-blue-500 focus:ring-2 focus:ring-blue-200 transition-all duration-200 outline-none text-gray-900 placeholder-gray-500 bg-white',
              error && 'border-red-500 focus:border-red-500 focus:ring-red-200',
              props.className
            ),
          })
        }
      />
      {error && error.message && <ErrorsFormAlert message={error.message} />}
    </div>
  );
};
