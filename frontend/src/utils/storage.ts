/**
 * Wrapper an toàn cho localStorage: không ném lỗi khi storage bị chặn
 * (chế độ ẩn danh, quota đầy, SSR...).
 */
export const storage = {
  get(key: string): string | null {
    try {
      return window.localStorage.getItem(key);
    } catch {
      return null;
    }
  },

  set(key: string, value: string): void {
    try {
      window.localStorage.setItem(key, value);
    } catch {
      // Bỏ qua: không lưu được thì ứng dụng vẫn hoạt động bình thường.
    }
  },

  remove(key: string): void {
    try {
      window.localStorage.removeItem(key);
    } catch {
      // Bỏ qua.
    }
  },
};
