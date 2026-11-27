import { type ChangeEvent, type FormEvent, useState } from 'react';

import { Alert, Button, Input } from '@/components';
import { PASSWORD_MIN_LENGTH } from '@/constants';
import {
  compactErrors,
  hasErrors,
  validateEmail,
  validatePassword,
  validateRequired,
} from '@/utils';

import { useRegister } from '../hooks';
import type { RegisterPayload } from '../types';

interface RegisterFormValues extends RegisterPayload {
  confirm_password: string;
}

type FormErrors = Partial<Record<keyof RegisterFormValues, string>>;

function validate(values: RegisterFormValues): FormErrors {
  return compactErrors({
    full_name: validateRequired(values.full_name, 'họ tên'),
    email: validateEmail(values.email),
    password: validatePassword(values.password),
    confirm_password:
      values.confirm_password !== values.password ? 'Mật khẩu nhập lại không khớp' : undefined,
  });
}

export interface RegisterFormProps {
  onSuccess: () => void;
}

export function RegisterForm({ onSuccess }: RegisterFormProps) {
  const { register, loading, error } = useRegister();
  const [values, setValues] = useState<RegisterFormValues>({
    full_name: '',
    email: '',
    password: '',
    confirm_password: '',
  });
  const [errors, setErrors] = useState<FormErrors>({});

  const fieldErrors: FormErrors = { ...error?.fieldErrors, ...errors };
  if (error?.code === 'CONFLICT' && !fieldErrors.email) {
    fieldErrors.email = 'Email này đã được sử dụng';
  }
  const showGeneralError = error && error.code !== 'VALIDATION_ERROR' && error.code !== 'CONFLICT';

  const handleChange = (event: ChangeEvent<HTMLInputElement>) => {
    const { name, value } = event.target;
    setValues((prev) => ({ ...prev, [name]: value }));
    setErrors((prev) => ({ ...prev, [name]: undefined }));
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const validationErrors = validate(values);
    setErrors(validationErrors);
    if (hasErrors(validationErrors)) return;

    const user = await register({
      full_name: values.full_name.trim(),
      email: values.email.trim(),
      password: values.password,
    });
    if (user) onSuccess();
  };

  return (
    <form className="form" onSubmit={handleSubmit} noValidate>
      {showGeneralError && (
        <Alert variant="error" title="Đăng ký thất bại">
          {error.message}
        </Alert>
      )}

      <Input
        label="Họ và tên"
        name="full_name"
        autoComplete="name"
        placeholder="Nguyễn Văn A"
        value={values.full_name}
        onChange={handleChange}
        error={fieldErrors.full_name}
        required
        autoFocus
      />
      <Input
        label="Email"
        name="email"
        type="email"
        autoComplete="email"
        placeholder="ban@congty.vn"
        value={values.email}
        onChange={handleChange}
        error={fieldErrors.email}
        required
      />
      <Input
        label="Mật khẩu"
        name="password"
        type="password"
        autoComplete="new-password"
        value={values.password}
        onChange={handleChange}
        error={fieldErrors.password}
        hint={`Tối thiểu ${PASSWORD_MIN_LENGTH} ký tự`}
        required
      />
      <Input
        label="Nhập lại mật khẩu"
        name="confirm_password"
        type="password"
        autoComplete="new-password"
        value={values.confirm_password}
        onChange={handleChange}
        error={fieldErrors.confirm_password}
        required
      />

      <Button type="submit" fullWidth loading={loading}>
        Tạo tài khoản
      </Button>
    </form>
  );
}
