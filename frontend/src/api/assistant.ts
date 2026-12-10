import { useMutation } from "@tanstack/react-query";

import { apiFetch } from "./client";
import type { AssistantChatRequest, AssistantChatResponse } from "./types";

/**
 * POST /assistant/chat : envoie l'historique (texte user/assistant, le dernier message
 * venant de l'utilisateur) et reçoit la réponse avec d'éventuelles propositions de mouvement.
 * Erreurs : 400 (corps invalide), 502 (fournisseur indisponible), 503 (assistant non configuré).
 */
export function useAssistantChat() {
  return useMutation({
    mutationFn: (input: AssistantChatRequest) =>
      apiFetch<AssistantChatResponse>("/assistant/chat", { method: "POST", body: input }),
  });
}
