/** Clés React Query, alignées sur les chemins de l'API (invalidation par préfixe). */
export const queryKeys = {
  products: ["products"] as const,
  product: (id: number) => ["products", id] as const,
  stock: ["stock"] as const,
  alerts: ["stock", "alerts"] as const,
  movements: (productId: number) => ["movements", { productId }] as const,
};
