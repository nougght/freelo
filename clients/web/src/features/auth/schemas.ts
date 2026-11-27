import { z } from 'zod';

// mirrors validate tags in openapi.yaml and the username check in the service
export const usernameSchema = z
  .string()
  .regex(/^[a-zA-Z0-9_]{3,32}$/, 'От 3 до 32 символов: латиница, цифры и _');

const email = z.email('Введите корректный email').max(256, 'Не длиннее 256 символов');

export const loginSchema = z.object({
  email,
  password: z.string().min(1, 'Введите пароль').max(72, 'Не длиннее 72 символов'),
});

export const signupSchema = z.object({
  displayName: z.string().trim().min(1, 'Введите имя').max(256, 'Не длиннее 256 символов'),
  username: usernameSchema,
  email,
  password: z.string().min(8, 'Не короче 8 символов').max(72, 'Не длиннее 72 символов'),
});

export type LoginValues = z.infer<typeof loginSchema>;
export type SignupValues = z.infer<typeof signupSchema>;
