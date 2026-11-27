type ClassValue = string | number | false | null | undefined;

/** Ghép class CSS, bỏ qua các giá trị falsy. Ví dụ: cn('btn', isActive && 'is-active'). */
export function cn(...values: ClassValue[]): string {
  return values.filter(Boolean).join(' ');
}
