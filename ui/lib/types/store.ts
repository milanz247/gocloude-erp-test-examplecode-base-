// Store domain types — mirrors Go backend domain/store.go

export type StoreType = "branch" | "warehouse";

export interface Store {
  id: number;
  name: string;
  code: string;
  type: StoreType;
  phone: string;
  email: string;
  address: string;
  city: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateStoreRequest {
  name: string;
  code: string;
  type: StoreType;
  phone: string;
  email: string;
  address: string;
  city: string;
}

export interface UpdateStoreRequest extends CreateStoreRequest {
  is_active: boolean;
}

export interface StoreListResponse {
  data: Store[];
  total: number;
}
