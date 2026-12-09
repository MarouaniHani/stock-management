import { useQuery } from "@tanstack/react-query";

import { apiFetch } from "./client";
import { queryKeys } from "./keys";
import type { StockLevel } from "./types";

/** GET /stock : stock actuel de tous les produits. */
export function useStock() {
  return useQuery({
    queryKey: queryKeys.stock,
    queryFn: ({ signal }) => apiFetch<StockLevel[]>("/stock", { signal }),
  });
}

/** GET /stock/alerts : produits sous leur seuil d'alerte. */
export function useAlerts() {
  return useQuery({
    queryKey: queryKeys.alerts,
    queryFn: ({ signal }) => apiFetch<StockLevel[]>("/stock/alerts", { signal }),
  });
}
