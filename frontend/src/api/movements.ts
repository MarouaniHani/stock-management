import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { apiFetch } from "./client";
import { queryKeys } from "./keys";
import type { Movement, NewMovement } from "./types";

/** GET /movements?productId= : historique d'un produit, du plus récent au plus ancien. */
export function useMovements(productId: number) {
  return useQuery({
    queryKey: queryKeys.movements(productId),
    queryFn: ({ signal }) => apiFetch<Movement[]>(`/movements?productId=${productId}`, { signal }),
  });
}

/** POST /movements (409 « stock insuffisant » si la sortie dépasse le stock). */
export function useCreateMovement() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: NewMovement) => apiFetch<Movement>("/movements", { method: "POST", body: input }),
    onSuccess: (movement) =>
      Promise.all([
        // ["stock"] couvre aussi ["stock", "alerts"].
        queryClient.invalidateQueries({ queryKey: queryKeys.stock }),
        queryClient.invalidateQueries({ queryKey: queryKeys.movements(movement.productId) }),
      ]),
  });
}
