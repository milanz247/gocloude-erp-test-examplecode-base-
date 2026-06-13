"use client";

import { useCallback, useEffect, useState } from "react";
import { Plus, RefreshCw, Search, Store as StoreIcon } from "lucide-react";
import { Toaster } from "@/components/ui/sonner";
import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Badge } from "@/components/ui/badge";
import { Separator } from "@/components/ui/separator";

import { StoreTable } from "@/components/stores/StoreTable";
import { StoreFormModal, type StoreFormValues } from "@/components/stores/StoreFormModal";
import { StoreDeleteDialog } from "@/components/stores/StoreDeleteDialog";

import {
  fetchStores,
  createStore,
  updateStore,
  deleteStore,
} from "@/lib/api/store";
import type { Store } from "@/lib/types/store";

export default function StoresPage() {
  // ── State ──────────────────────────────────────────────────────────────────
  const [stores, setStores]             = useState<Store[]>([]);
  const [filtered, setFiltered]         = useState<Store[]>([]);
  const [search, setSearch]             = useState("");
  const [fetchLoading, setFetchLoading] = useState(true);
  const [mutateLoading, setMutateLoading] = useState(false);

  // Modal / dialog state
  const [formOpen, setFormOpen]           = useState(false);
  const [formMode, setFormMode]           = useState<"create" | "edit">("create");
  const [editTarget, setEditTarget]       = useState<Store | null>(null);
  const [deleteOpen, setDeleteOpen]       = useState(false);
  const [deleteTarget, setDeleteTarget]   = useState<Store | null>(null);

  // ── Data fetching ──────────────────────────────────────────────────────────
  const loadStores = useCallback(async () => {
    setFetchLoading(true);
    try {
      const res = await fetchStores();
      setStores(res.data ?? []);
    } catch (err: unknown) {
      toast.error("Failed to load stores", {
        description: err instanceof Error ? err.message : "Unknown error",
      });
    } finally {
      setFetchLoading(false);
    }
  }, []);

  useEffect(() => {
    loadStores();
  }, [loadStores]);

  // ── Client-side search filter ──────────────────────────────────────────────
  useEffect(() => {
    const q = search.trim().toLowerCase();
    if (!q) {
      setFiltered(stores);
      return;
    }
    setFiltered(
      stores.filter(
        (s) =>
          s.name.toLowerCase().includes(q) ||
          s.code.toLowerCase().includes(q) ||
          s.city.toLowerCase().includes(q) ||
          s.type.toLowerCase().includes(q)
      )
    );
  }, [search, stores]);

  // ── CRUD handlers ──────────────────────────────────────────────────────────
  const handleCreate = () => {
    setEditTarget(null);
    setFormMode("create");
    setFormOpen(true);
  };

  const handleEdit = (store: Store) => {
    setEditTarget(store);
    setFormMode("edit");
    setFormOpen(true);
  };

  const handleDeleteIntent = (store: Store) => {
    setDeleteTarget(store);
    setDeleteOpen(true);
  };

  const handleFormSubmit = async (values: StoreFormValues) => {
    setMutateLoading(true);
    try {
      if (formMode === "create") {
        const newStore = await createStore({
          name:    values.name,
          code:    values.code,
          type:    values.type,
          phone:   values.phone ?? "",
          email:   values.email ?? "",
          address: values.address ?? "",
          city:    values.city ?? "",
        });
        setStores((prev) => [...prev, newStore]);
        toast.success("Store created", {
          description: `${newStore.name} (${newStore.code}) has been added.`,
        });
      } else if (formMode === "edit" && editTarget) {
        const updated = await updateStore(editTarget.id, {
          name:      values.name,
          code:      values.code,
          type:      values.type,
          phone:     values.phone ?? "",
          email:     values.email ?? "",
          address:   values.address ?? "",
          city:      values.city ?? "",
          is_active: values.is_active,
        });
        setStores((prev) =>
          prev.map((s) => (s.id === updated.id ? updated : s))
        );
        toast.success("Store updated", {
          description: `${updated.name} has been saved.`,
        });
      }
      setFormOpen(false);
    } catch (err: unknown) {
      toast.error(
        formMode === "create" ? "Failed to create store" : "Failed to update store",
        { description: err instanceof Error ? err.message : "Unknown error" }
      );
    } finally {
      setMutateLoading(false);
    }
  };

  const handleDeleteConfirm = async () => {
    if (!deleteTarget) return;
    setMutateLoading(true);
    try {
      await deleteStore(deleteTarget.id);
      setStores((prev) => prev.filter((s) => s.id !== deleteTarget.id));
      toast.success("Store deleted", {
        description: `${deleteTarget.name} has been removed.`,
      });
      setDeleteOpen(false);
      setDeleteTarget(null);
    } catch (err: unknown) {
      toast.error("Failed to delete store", {
        description: err instanceof Error ? err.message : "Unknown error",
      });
    } finally {
      setMutateLoading(false);
    }
  };

  // ── Derived stats ──────────────────────────────────────────────────────────
  const activeCount    = stores.filter((s) => s.is_active).length;
  const branchCount    = stores.filter((s) => s.type === "branch").length;
  const warehouseCount = stores.filter((s) => s.type === "warehouse").length;

  // ── Render ─────────────────────────────────────────────────────────────────
  return (
    <>
      <Toaster richColors position="top-right" />

      <div className="min-h-screen bg-background">
        {/* ── Top header bar ───────────────────────────────────────────── */}
        <header className="sticky top-0 z-10 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
          <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
            <div className="flex h-16 items-center justify-between">
              <div className="flex items-center gap-3">
                <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground">
                  <StoreIcon className="h-4 w-4" />
                </div>
                <div>
                  <h1 className="text-base font-bold leading-none">
                    Store Management
                  </h1>
                  <p className="text-xs text-muted-foreground">
                    Branches &amp; Warehouses
                  </p>
                </div>
              </div>
              <Button
                id="add-store-btn"
                onClick={handleCreate}
                size="sm"
                className="gap-1.5"
              >
                <Plus className="h-4 w-4" />
                Add Store
              </Button>
            </div>
          </div>
        </header>

        <main className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-6">

          {/* ── Stats row ──────────────────────────────────────────────── */}
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
            {[
              { label: "Total Stores",  value: stores.length,    color: "text-foreground" },
              { label: "Active",        value: activeCount,      color: "text-emerald-600" },
              { label: "Branches",      value: branchCount,      color: "text-blue-600" },
              { label: "Warehouses",    value: warehouseCount,   color: "text-amber-600" },
            ].map((stat) => (
              <div
                key={stat.label}
                className="rounded-xl border bg-card p-4 shadow-sm space-y-1"
              >
                <p className="text-xs text-muted-foreground font-medium uppercase tracking-wider">
                  {stat.label}
                </p>
                <p className={`text-3xl font-bold tabular-nums ${stat.color}`}>
                  {fetchLoading ? (
                    <span className="animate-pulse text-muted-foreground">—</span>
                  ) : (
                    stat.value
                  )}
                </p>
              </div>
            ))}
          </div>

          <Separator />

          {/* ── Toolbar: search + refresh ───────────────────────────────── */}
          <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
            <div className="relative w-full sm:max-w-xs">
              <Search className="absolute left-2.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none" />
              <Input
                id="store-search-input"
                placeholder="Search by name, code, city…"
                className="pl-8"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <div className="flex items-center gap-2">
              {search && (
                <Badge variant="secondary" className="text-xs">
                  {filtered.length} of {stores.length} results
                </Badge>
              )}
              <Button
                id="refresh-stores-btn"
                variant="outline"
                size="sm"
                onClick={loadStores}
                disabled={fetchLoading}
                className="gap-1.5"
              >
                <RefreshCw
                  className={`h-3.5 w-3.5 ${fetchLoading ? "animate-spin" : ""}`}
                />
                Refresh
              </Button>
            </div>
          </div>

          {/* ── Data table ─────────────────────────────────────────────── */}
          <StoreTable
            stores={filtered}
            loading={fetchLoading}
            onEdit={handleEdit}
            onDelete={handleDeleteIntent}
          />
        </main>
      </div>

      {/* ── Modals ─────────────────────────────────────────────────────── */}
      <StoreFormModal
        open={formOpen}
        mode={formMode}
        initialData={editTarget}
        loading={mutateLoading}
        onSubmit={handleFormSubmit}
        onClose={() => setFormOpen(false)}
      />

      <StoreDeleteDialog
        open={deleteOpen}
        store={deleteTarget}
        loading={mutateLoading}
        onConfirm={handleDeleteConfirm}
        onCancel={() => {
          setDeleteOpen(false);
          setDeleteTarget(null);
        }}
      />
    </>
  );
}
