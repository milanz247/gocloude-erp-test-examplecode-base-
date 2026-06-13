"use client";

import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";

import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import type { Store } from "@/lib/types/store";

// ── Zod schema — mirrors Go binding tags ─────────────────────────────────────
const storeSchema = z.object({
  name: z.string().min(2, "Name must be at least 2 characters").max(150),
  code: z.string().min(2, "Code must be at least 2 characters").max(20).regex(/^[A-Z0-9_-]+$/i, "Only letters, numbers, hyphens and underscores"),
  type: z.enum(["branch", "warehouse"] as const, { error: "Select a type" }),
  phone: z.string().max(30),
  email: z.union([z.string().email("Invalid email address"), z.literal("")]),
  address: z.string().max(500),
  city: z.string().max(100),
  is_active: z.boolean(),
});

export type StoreFormValues = z.infer<typeof storeSchema>;

interface StoreFormModalProps {
  open: boolean;
  mode: "create" | "edit";
  initialData?: Store | null;
  loading: boolean;
  onSubmit: (values: StoreFormValues) => void;
  onClose: () => void;
}

export function StoreFormModal({
  open,
  mode,
  initialData,
  loading,
  onSubmit,
  onClose,
}: StoreFormModalProps) {
  const form = useForm<StoreFormValues>({
    resolver: zodResolver(storeSchema),
    defaultValues: {
      name: "",
      code: "",
      type: "branch",
      phone: "",
      email: "",
      address: "",
      city: "",
      is_active: true,
    },
  });

  // Populate form when editing
  useEffect(() => {
    if (open && mode === "edit" && initialData) {
      form.reset({
        name: initialData.name,
        code: initialData.code,
        type: initialData.type,
        phone: initialData.phone ?? "",
        email: initialData.email ?? "",
        address: initialData.address ?? "",
        city: initialData.city ?? "",
        is_active: initialData.is_active,
      });
    } else if (open && mode === "create") {
      form.reset({
        name: "", code: "", type: "branch",
        phone: "", email: "", address: "", city: "",
        is_active: true,
      });
    }
  }, [open, mode, initialData, form]);

  return (
    <Dialog open={open} onOpenChange={(v) => !v && onClose()}>
      <DialogContent className="sm:max-w-[560px] max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="text-xl font-bold">
            {mode === "create" ? "➕ Add New Store" : "✏️ Edit Store"}
          </DialogTitle>
        </DialogHeader>

        <Separator />

        <Form {...form}>
          <form
            id="store-form"
            onSubmit={form.handleSubmit(onSubmit)}
            className="space-y-5 py-2"
          >
            {/* Row 1: Name + Code */}
            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Store Name *</FormLabel>
                    <FormControl>
                      <Input
                        id="store-name-input"
                        placeholder="e.g. Main Branch"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="code"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Store Code *</FormLabel>
                    <FormControl>
                      <Input
                        id="store-code-input"
                        placeholder="e.g. BR-001"
                        {...field}
                        onChange={(e) =>
                          field.onChange(e.target.value.toUpperCase())
                        }
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* Row 2: Type */}
            <FormField
              control={form.control}
              name="type"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Store Type *</FormLabel>
                  <Select onValueChange={field.onChange} value={field.value}>
                    <FormControl>
                      <SelectTrigger id="store-type-select">
                        <SelectValue placeholder="Select type" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="branch">🏪 Branch</SelectItem>
                      <SelectItem value="warehouse">🏭 Warehouse</SelectItem>
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Row 3: Phone + Email */}
            <div className="grid grid-cols-2 gap-4">
              <FormField
                control={form.control}
                name="phone"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Phone</FormLabel>
                    <FormControl>
                      <Input
                        id="store-phone-input"
                        placeholder="+94 11 234 5678"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="email"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Email</FormLabel>
                    <FormControl>
                      <Input
                        id="store-email-input"
                        type="email"
                        placeholder="branch@company.com"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {/* Row 4: City */}
            <FormField
              control={form.control}
              name="city"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>City</FormLabel>
                  <FormControl>
                    <Input
                      id="store-city-input"
                      placeholder="e.g. Colombo"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Row 5: Address */}
            <FormField
              control={form.control}
              name="address"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Address</FormLabel>
                  <FormControl>
                    <Input
                      id="store-address-input"
                      placeholder="123 Main St, Colombo 01"
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            {/* Row 6: Active toggle — only shown in edit mode */}
            {mode === "edit" && (
              <FormField
                control={form.control}
                name="is_active"
                render={({ field }) => (
                  <FormItem className="flex items-center gap-3 rounded-lg border p-3">
                    <FormControl>
                      <input
                        id="store-active-toggle"
                        type="checkbox"
                        className="h-4 w-4 accent-primary cursor-pointer"
                        checked={field.value}
                        onChange={field.onChange}
                      />
                    </FormControl>
                    <div>
                      <FormLabel className="cursor-pointer">Active</FormLabel>
                      <p className="text-xs text-muted-foreground">
                        Inactive stores are hidden from POS selection
                      </p>
                    </div>
                  </FormItem>
                )}
              />
            )}
          </form>
        </Form>

        <Separator />

        <DialogFooter className="gap-2">
          <Button
            id="store-cancel-btn"
            type="button"
            variant="outline"
            onClick={onClose}
            disabled={loading}
          >
            Cancel
          </Button>
          <Button
            id="store-submit-btn"
            type="submit"
            form="store-form"
            disabled={loading}
          >
            {loading
              ? mode === "create"
                ? "Creating…"
                : "Saving…"
              : mode === "create"
                ? "Create Store"
                : "Save Changes"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
