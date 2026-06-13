"use client";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Pencil, Trash2, Store as StoreIcon, Warehouse } from "lucide-react";
import type { Store } from "@/lib/types/store";

interface StoreTableProps {
  stores: Store[];
  loading: boolean;
  onEdit: (store: Store) => void;
  onDelete: (store: Store) => void;
}

export function StoreTable({
  stores,
  loading,
  onEdit,
  onDelete,
}: StoreTableProps) {
  if (loading) {
    return (
      <div className="flex flex-col items-center justify-center py-20 gap-3 text-muted-foreground">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-primary border-t-transparent" />
        <p className="text-sm">Loading stores…</p>
      </div>
    );
  }

  if (stores.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-20 gap-3 text-muted-foreground">
        <StoreIcon className="h-10 w-10 opacity-40" />
        <p className="text-sm font-medium">No stores found</p>
        <p className="text-xs">Add your first store to get started.</p>
      </div>
    );
  }

  return (
    <div className="rounded-lg border overflow-hidden">
      <Table>
        <TableHeader>
          <TableRow className="bg-muted/50 hover:bg-muted/50">
            <TableHead className="w-[90px] font-semibold">Code</TableHead>
            <TableHead className="font-semibold">Name</TableHead>
            <TableHead className="w-[130px] font-semibold">Type</TableHead>
            <TableHead className="font-semibold">City</TableHead>
            <TableHead className="font-semibold hidden md:table-cell">
              Phone
            </TableHead>
            <TableHead className="w-[100px] font-semibold">Status</TableHead>
            <TableHead className="w-[100px] text-right font-semibold">
              Actions
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {stores.map((store) => (
            <TableRow
              key={store.id}
              className="group transition-colors hover:bg-muted/40"
            >
              {/* Code */}
              <TableCell>
                <span className="font-mono text-xs bg-muted rounded px-1.5 py-0.5 font-semibold tracking-wider">
                  {store.code}
                </span>
              </TableCell>

              {/* Name */}
              <TableCell className="font-medium">{store.name}</TableCell>

              {/* Type */}
              <TableCell>
                <span className="inline-flex items-center gap-1.5 text-sm">
                  {store.type === "branch" ? (
                    <>
                      <StoreIcon className="h-3.5 w-3.5 text-blue-500" />
                      <span className="capitalize">{store.type}</span>
                    </>
                  ) : (
                    <>
                      <Warehouse className="h-3.5 w-3.5 text-amber-500" />
                      <span className="capitalize">{store.type}</span>
                    </>
                  )}
                </span>
              </TableCell>

              {/* City */}
              <TableCell className="text-muted-foreground">
                {store.city || "—"}
              </TableCell>

              {/* Phone */}
              <TableCell className="text-muted-foreground hidden md:table-cell">
                {store.phone || "—"}
              </TableCell>

              {/* Status badge */}
              <TableCell>
                {store.is_active ? (
                  <Badge
                    variant="outline"
                    className="border-emerald-400 text-emerald-600 bg-emerald-50 dark:bg-emerald-950/40"
                  >
                    Active
                  </Badge>
                ) : (
                  <Badge
                    variant="outline"
                    className="border-slate-300 text-slate-500 bg-slate-50 dark:bg-slate-900/40"
                  >
                    Inactive
                  </Badge>
                )}
              </TableCell>

              {/* Actions */}
              <TableCell className="text-right">
                <div className="flex items-center justify-end gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                  <Button
                    id={`edit-store-${store.id}`}
                    variant="ghost"
                    size="icon-sm"
                    title="Edit store"
                    onClick={() => onEdit(store)}
                  >
                    <Pencil className="h-3.5 w-3.5" />
                  </Button>
                  <Button
                    id={`delete-store-${store.id}`}
                    variant="ghost"
                    size="icon-sm"
                    title="Delete store"
                    onClick={() => onDelete(store)}
                    className="text-destructive hover:text-destructive hover:bg-destructive/10"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </Button>
                </div>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
