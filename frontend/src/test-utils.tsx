/**
 * Utilitaires de test partagés (tests uniquement).
 */
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render } from "@testing-library/react-native";
import { http, HttpResponse } from "msw";
import type { ReactElement } from "react";

import { apiUrl } from "./mocks/handlers";
import { server } from "./mocks/server";

export function createTestQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: Infinity },
      // gcTime: Infinity => aucun minuteur de ramasse-miettes (5 min par défaut) qui retiendrait le worker Jest après les tests.
      mutations: { retry: false, gcTime: Infinity },
    },
  });
}

/** Rend `ui` dans un QueryClientProvider neuf (retry désactivé) : chaque test est indépendant. */
export async function renderWithClient(ui: ReactElement) {
  const queryClient = createTestQueryClient();
  const result = await render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
  return { ...result, queryClient };
}

type Method = "get" | "post" | "patch" | "delete";

/** La prochaine requête `method path` répond `status` avec {error: message} ; les suivantes reviennent à la normale. */
export function failOnce(method: Method, path: string, status = 500, message = "erreur interne") {
  server.use(http[method](apiUrl(path), () => HttpResponse.json({ error: message }, { status }), { once: true }));
}

/** `GET path` renvoie toujours `body` (ex. liste vide). */
export function respondWith(path: string, body: unknown) {
  server.use(http.get(apiUrl(path), () => HttpResponse.json(body as never)));
}

/**
 * Bloque `GET path` jusqu'à l'appel de release() (pour observer l'état de chargement),
 * puis laisse passer vers les handlers normaux.
 */
export function holdGet(path: string): { release: () => void } {
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  server.use(
    http.get(apiUrl(path), async () => {
      await gate;
      return undefined; // passe au handler suivant (comportement normal)
    }),
  );
  return { release };
}

/** La prochaine requête `method path` échoue au niveau réseau (API injoignable). */
export function networkErrorOnce(method: Method, path: string) {
  server.use(http[method](apiUrl(path), () => HttpResponse.error(), { once: true }));
}

/**
 * Bloque `POST path` jusqu'à l'appel de release() (pour observer l'état « envoi en cours »),
 * puis laisse passer vers les handlers normaux.
 */
export function holdPost(path: string): { release: () => void } {
  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  server.use(
    http.post(apiUrl(path), async () => {
      await gate;
      return undefined;
    }),
  );
  return { release };
}
