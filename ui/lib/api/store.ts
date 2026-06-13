// Typed API client for the Store module.
// Mirrors Go REST endpoints at /api/v1/stores.
// Uses plain fetch — consistent with existing codebase (no Axios/TanStack).

import type {
  Store,
  CreateStoreRequest,
  UpdateStoreRequest,
  StoreListResponse,
} from "@/lib/types/store";

const BASE = "/api/v1/stores";

async function handleResponse<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body?.error ?? `HTTP ${res.status}: ${res.statusText}`);
  }
  // 204 No Content has no body
  if (res.status === 204) return undefined as unknown as T;
  return res.json() as Promise<T>;
}

/** GET /api/v1/stores — list all stores */
export async function fetchStores(): Promise<StoreListResponse> {
  const res = await fetch(BASE);
  return handleResponse<StoreListResponse>(res);
}

/** GET /api/v1/stores/:id — get one store */
export async function fetchStore(id: number): Promise<Store> {
  const res = await fetch(`${BASE}/${id}`);
  return handleResponse<Store>(res);
}

/** POST /api/v1/stores — create a store */
export async function createStore(data: CreateStoreRequest): Promise<Store> {
  const res = await fetch(BASE, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return handleResponse<Store>(res);
}

/** PUT /api/v1/stores/:id — update a store */
export async function updateStore(
  id: number,
  data: UpdateStoreRequest
): Promise<Store> {
  const res = await fetch(`${BASE}/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return handleResponse<Store>(res);
}

/** DELETE /api/v1/stores/:id — delete a store */
export async function deleteStore(id: number): Promise<void> {
  const res = await fetch(`${BASE}/${id}`, { method: "DELETE" });
  return handleResponse<void>(res);
}
