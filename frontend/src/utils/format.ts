const LOCALE = 'vi-VN';

const dateFormatter = new Intl.DateTimeFormat(LOCALE, {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
});

const dateTimeFormatter = new Intl.DateTimeFormat(LOCALE, {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
});

function toDate(value: string | number | Date): Date | null {
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

/** Định dạng ngày (dd/mm/yyyy). Trả về "—" nếu giá trị không hợp lệ. */
export function formatDate(value: string | number | Date | null | undefined): string {
  if (value == null) return '—';
  const date = toDate(value);
  return date ? dateFormatter.format(date) : '—';
}

/** Định dạng ngày giờ (dd/mm/yyyy hh:mm). Trả về "—" nếu giá trị không hợp lệ. */
export function formatDateTime(value: string | number | Date | null | undefined): string {
  if (value == null) return '—';
  const date = toDate(value);
  return date ? dateTimeFormatter.format(date) : '—';
}

/** Lấy chữ cái đầu của họ tên để hiển thị avatar. */
export function getInitials(fullName: string | null | undefined, fallback = '?'): string {
  const parts = (fullName ?? '').trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return fallback;
  const first = parts[0]?.[0] ?? '';
  const last = parts.length > 1 ? (parts[parts.length - 1]?.[0] ?? '') : '';
  return (first + last).toUpperCase();
}
