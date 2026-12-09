import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { apiFetch } from "./client";
import { queryKeys } from "./keys";
import type { NewProduct, Product, ProductUpdate } from "./types";

/** GET /products (triés par SKU côté serveur). */
export function useProducts() {
  return useQuery({
    queryKey: queryKeys.products,
    queryFn: ({ signal }) => apiFetch<Product[]>("/products", { signal }),
  });
}

/** GET /products/{id}. */
export function useProduct(id: number) {
  return useQuery({
    queryKey: queryKeys.product(id),
    queryFn: ({ signal }) => apiFetch<Product>(`/products/${id}`, { signal }),
  });
}

/** Un produit modifié change aussi les lignes de stock (nom, unité, seuil). */
function useInvalidateProducts() {
  const queryClient = useQueryClient();
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: queryKeys.products }),
      queryClient.invalidateQueries({ queryKey: queryKeys.stock }),
    ]);
}

/** POST /products. */
export function useCreateProduct() {
  const invalidate = useInvalidateProducts();
  return useMutation({
    mutationFn: (input: NewProduct) => apiFetch<Product>("/products", { method: "POST", body: input }),
    onSuccess: invalidate,
  });
}

/** PATCH /products/{id}. */
export function useUpdateProduct() {
  const invalidate = useInvalidateProducts();
  return useMutation({
    mutationFn: ({ id, ...patch }: ProductUpdate & { id: number }) =>
      apiFetch<Product>(`/products/${id}`, { method: "PATCH", body: patch }),
    onSuccess: invalidate,
  });
}

/** DELETE /products/{id} (409 si le produit a des mouvements). */
export function useDeleteProduct() {
  const invalidate = useInvalidateProducts();
  return useMutation({
    mutationFn: (id: number) => apiFetch<void>(`/products/${id}`, { method: "DELETE" }),
    onSuccess: invalidate,
  });
}
