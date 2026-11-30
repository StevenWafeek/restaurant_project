export type UserRole = "user" | "admin";

export interface Menu {
  id: number;
  name: string;
  price: number;
  category: string;
  availability: boolean;
  discountPercent: number | null;
  imageUrl: string;
}

export type MenuInput = Omit<Menu, "id">;

interface ApiError {
  message?: string;
  error?: string;
}

const apiUrl = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:3000";

export async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
  token?: string,
): Promise<T> {
  const headers = new Headers(options.headers);
  if (
    options.body &&
    !(options.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${apiUrl}${path}`, {
    ...options,
    headers,
  });
  const body: unknown = await response.json();

  if (!response.ok) {
    const error = body as ApiError;
    throw new Error(
      error.message ?? error.error ?? `Request failed (${response.status})`,
    );
  }

  return body as T;
}
