import { type ChangeEvent, type FormEvent, useState } from 'react';

import { Alert, Button, Input } from '@/components';
import { compactErrors, hasErrors, validateEmail, validateRequired } from '@/utils';

import { useLogin } from '../hooks';
import type { LoginPayload } from '../types';

type FormErrors = Partial<Record<keyof LoginPayload, string>>;

function validate(values: LoginPayload): FormErrors {
  return compactErrors({
    email: validateEmail(values.email),
    password: validateRequired(values.password, 'mật khẩu'),
  });
}

export interface LoginFormProps {
  onSuccess: () => void;
}

export function LoginForm({ onSuccess }: LoginFormProps) {
  const { login, loading, error } = useLogin();
  const [values, setValues] = useState<LoginPayload>({ email: '', password: '' });
  const [errors, setErrors] = useState<FormErrors>({});

  const fieldErrors: FormErrors = { ...error?.fieldErrors, ...errors };
  const showGeneralError = error && error.code !== 'VALIDATION_ERROR';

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

    const user = await login({ email: values.email.trim(), password: values.password });
    if (user) onSuccess();
  };

  return (
    <form className="form" onSubmit={handleSubmit} noValidate>
      {showGeneralError && (
        <Alert variant="error" title="Đăng nhập thất bại">
          {error.code === 'UNAUTHORIZED' ? 'Email hoặc mật khẩu không đúng.' : error.message}
        </Alert>
      )}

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
        autoFocus
      />
      <Input
        label="Mật khẩu"
        name="password"
        type="password"
        autoComplete="current-password"
        placeholder="••••••••"
        value={values.password}
        onChange={handleChange}
        error={fieldErrors.password}
        required
      />

      <Button type="submit" fullWidth loading={loading}>
        Đăng nhập
      </Button>
    </form>
  );
}
