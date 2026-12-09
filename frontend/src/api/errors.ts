import { ApiError } from "./client";

/** Message à afficher pour une erreur de requête (message de l'API si disponible). */
export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  return "Le serveur est injoignable. Vérifiez la connexion et réessayez.";
}

export function isNotFound(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}
