import { fireEvent, screen, waitFor } from "@testing-library/react-native";

import { getRequests, queueAssistantReply, type MovementProposal } from "../mocks/data";
import { failOnce, holdPost, networkErrorOnce, renderWithClient } from "../test-utils";
import { AssistantScreen } from "./AssistantScreen";

jest.mock("expo-router", () => require("../mocks/expoRouter").expoRouterMock);

const PLACEHOLDER = "Posez votre question…";
const THINKING = "L'assistant réfléchit…";
const MSG_503 = "L'assistant n'est pas configuré (clé API absente sur le serveur).";
const MSG_502 = "L'assistant est momentanément indisponible. Réessayez dans un instant.";

/** Sortie de 2 câbles RJ45 (stock 12 dans les données de test). */
const sortieCables: MovementProposal = {
  productId: 1,
  sku: "CAB-001",
  name: "Câble RJ45",
  unit: "pièce",
  type: "out",
  quantity: 2,
  comment: "Chantier Dupont",
  currentStock: 12,
};

/** Entrée de 50 boîtes de vis (stock 3), sans commentaire. */
const entreeVis: MovementProposal = {
  productId: 2,
  sku: "VIS-002",
  name: "Vis inox",
  unit: "boîte",
  type: "in",
  quantity: 50,
  currentStock: 3,
};

const input = () => screen.getByPlaceholderText(PLACEHOLDER);
const sendButton = () => screen.getByRole("button", { name: "Envoyer" });

async function renderAssistant() {
  await renderWithClient(<AssistantScreen />);
  expect(input()).toBeOnTheScreen();
}

async function send(text: string) {
  await fireEvent.changeText(input(), text);
  await fireEvent.press(sendButton());
}

describe("AssistantScreen : saisie", () => {
  it("affiche le champ « Posez votre question… » et le bouton « Envoyer », désactivé quand la saisie est vide", async () => {
    await renderAssistant();

    expect(sendButton()).toBeDisabled();
  });

  it("le bouton reste désactivé pour une saisie faite d'espaces, et rien n'est envoyé", async () => {
    await renderAssistant();

    await fireEvent.changeText(input(), "   \n  ");
    expect(sendButton()).toBeDisabled();
    await fireEvent.press(sendButton());

    expect(getRequests("POST", "/assistant/chat")).toHaveLength(0);
  });

  it("le bouton s'active dès qu'une question est saisie", async () => {
    await renderAssistant();

    await fireEvent.changeText(input(), "Combien de câbles ?");

    expect(sendButton()).toBeEnabled();
  });
});

describe("AssistantScreen : conversation (POST /assistant/chat)", () => {
  it("envoi : bulle utilisateur, indicateur « L'assistant réfléchit… », puis bulle de réponse", async () => {
    queueAssistantReply({ reply: "Il reste 12 câbles RJ45 en stock.", proposals: [] });
    await renderAssistant();
    const gate = holdPost("/assistant/chat");

    await send("Combien de câbles ?");

    expect(await screen.findByText("Combien de câbles ?")).toBeOnTheScreen();
    expect(await screen.findByText(THINKING)).toBeOnTheScreen();

    gate.release();

    expect(await screen.findByText("Il reste 12 câbles RJ45 en stock.")).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText(THINKING)).not.toBeOnTheScreen());
    expect(screen.getByText("Combien de câbles ?")).toBeOnTheScreen();

    const posts = getRequests("POST", "/assistant/chat");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ messages: [{ role: "user", content: "Combien de câbles ?" }] });
  });

  it("pendant la requête, « Envoyer » est désactivé même avec une nouvelle saisie", async () => {
    await renderAssistant();
    const gate = holdPost("/assistant/chat");

    await send("Première question");
    expect(await screen.findByText(THINKING)).toBeOnTheScreen();

    await fireEvent.changeText(input(), "Deuxième question");
    expect(sendButton()).toBeDisabled();
    await fireEvent.press(sendButton());

    gate.release();
    await waitFor(() => expect(screen.queryByText(THINKING)).not.toBeOnTheScreen());
    expect(getRequests("POST", "/assistant/chat")).toHaveLength(1);
  });

  it("au 2e envoi, le corps contient tout l'historique user/assistant (texte seulement, sans propositions)", async () => {
    queueAssistantReply(
      { reply: "Je vous propose de sortir 2 câbles.", proposals: [sortieCables] },
      { reply: "Il en restera 10.", proposals: [] },
    );
    await renderAssistant();

    await send("Sors 2 câbles pour le chantier Dupont");
    expect(await screen.findByText("Je vous propose de sortir 2 câbles.")).toBeOnTheScreen();

    await send("Il en restera combien ?");
    expect(await screen.findByText("Il en restera 10.")).toBeOnTheScreen();

    const posts = getRequests("POST", "/assistant/chat");
    expect(posts).toHaveLength(2);
    expect(posts[1].body).toEqual({
      messages: [
        { role: "user", content: "Sors 2 câbles pour le chantier Dupont" },
        { role: "assistant", content: "Je vous propose de sortir 2 câbles." },
        { role: "user", content: "Il en restera combien ?" },
      ],
    });
  });

  it("réponse de plus de 4000 caractères (cas défensif) : l'historique suivant la tronque à 4000 caractères max, « … » compris, et la requête réussit", async () => {
    const longReply = "Début de la réponse. " + "a".repeat(5000);
    queueAssistantReply(
      { reply: longReply, proposals: [] },
      { reply: "Bien reçu, voici la suite.", proposals: [] },
    );
    await renderAssistant();

    await send("Raconte-moi tout");
    expect(await screen.findByText(/^Début de la réponse\./)).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText(THINKING)).not.toBeOnTheScreen());

    await send("Et ensuite ?");
    expect(await screen.findByText("Bien reçu, voici la suite.")).toBeOnTheScreen();

    const posts = getRequests("POST", "/assistant/chat");
    expect(posts).toHaveLength(2);
    const { messages } = posts[1].body as { messages: { role: string; content: string }[] };
    expect(messages).toHaveLength(3);
    expect(messages[0]).toEqual({ role: "user", content: "Raconte-moi tout" });
    expect(messages[2]).toEqual({ role: "user", content: "Et ensuite ?" });

    const assistant = messages[1];
    expect(assistant.role).toBe("assistant");
    expect(Array.from(assistant.content).length).toBeLessThanOrEqual(4000);
    expect(assistant.content.endsWith("…")).toBe(true);
    expect(assistant.content.endsWith("……")).toBe(false);
    expect(assistant.content.startsWith("Début de la réponse.")).toBe(true);
    expect(longReply.startsWith(assistant.content.slice(0, -1))).toBe(true);
  });
});

describe("AssistantScreen : propositions de mouvement", () => {
  it("affiche une carte par proposition : nom, SKU, Entrée/Sortie, quantité et unité, commentaire, stock au moment de la proposition", async () => {
    queueAssistantReply({ reply: "Voici mes propositions.", proposals: [sortieCables, entreeVis] });
    await renderAssistant();

    await send("Sors 2 câbles et rentre 50 boîtes de vis");
    expect(await screen.findByText("Voici mes propositions.")).toBeOnTheScreen();

    // Sortie de câbles
    expect(screen.getByText("Câble RJ45")).toBeOnTheScreen();
    expect(screen.getByText("CAB-001")).toBeOnTheScreen();
    expect(screen.getByText("Sortie")).toBeOnTheScreen();
    expect(screen.getByText(/^2\s*pièce$/)).toBeOnTheScreen();
    expect(screen.getByText("Chantier Dupont")).toBeOnTheScreen();
    expect(screen.getByText(/Stock au moment de la proposition : 12 pièce/)).toBeOnTheScreen();

    // Entrée de vis
    expect(screen.getByText("Vis inox")).toBeOnTheScreen();
    expect(screen.getByText("VIS-002")).toBeOnTheScreen();
    expect(screen.getByText("Entrée")).toBeOnTheScreen();
    expect(screen.getByText(/^50\s*boîte$/)).toBeOnTheScreen();
    expect(screen.getByText(/Stock au moment de la proposition : 3 boîte/)).toBeOnTheScreen();
    expect(screen.queryByText(/Stock actuel/)).not.toBeOnTheScreen();

    expect(screen.getAllByRole("button", { name: "Confirmer" })).toHaveLength(2);
    expect(screen.getAllByRole("button", { name: "Annuler" })).toHaveLength(2);

    // Rien n'est enregistré sans confirmation.
    expect(getRequests("POST", "/movements")).toHaveLength(0);
  });

  it("« Confirmer » envoie exactement {productId, type, quantity, comment} à POST /movements puis affiche « Mouvement enregistré »", async () => {
    queueAssistantReply({ reply: "Je vous propose cette sortie.", proposals: [sortieCables] });
    await renderAssistant();
    await send("Sors 2 câbles");
    await screen.findByText("Je vous propose cette sortie.");

    await fireEvent.press(screen.getByRole("button", { name: "Confirmer" }));

    expect(await screen.findByText("Mouvement enregistré")).toBeOnTheScreen();
    const posts = getRequests("POST", "/movements");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ productId: 1, type: "out", quantity: 2, comment: "Chantier Dupont" });
    expect(screen.queryByRole("button", { name: "Confirmer" })).not.toBeOnTheScreen();
  });

  it("« Confirmer » sans commentaire : le corps n'a pas de champ comment", async () => {
    queueAssistantReply({ reply: "Je vous propose cette entrée.", proposals: [entreeVis] });
    await renderAssistant();
    await send("Rentre 50 boîtes de vis");
    await screen.findByText("Je vous propose cette entrée.");

    await fireEvent.press(screen.getByRole("button", { name: "Confirmer" }));

    expect(await screen.findByText("Mouvement enregistré")).toBeOnTheScreen();
    const posts = getRequests("POST", "/movements");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ productId: 2, type: "in", quantity: 50 });
  });

  it("« Annuler » n'envoie rien à POST /movements et affiche « Proposition annulée »", async () => {
    queueAssistantReply({ reply: "Je vous propose cette sortie.", proposals: [sortieCables] });
    await renderAssistant();
    await send("Sors 2 câbles");
    await screen.findByText("Je vous propose cette sortie.");

    await fireEvent.press(screen.getByRole("button", { name: "Annuler" }));

    expect(await screen.findByText("Proposition annulée")).toBeOnTheScreen();
    expect(screen.queryByRole("button", { name: "Confirmer" })).not.toBeOnTheScreen();
    expect(getRequests("POST", "/movements")).toHaveLength(0);
  });

  it("confirmation refusée (409) : le message de l'API s'affiche, sans « Mouvement enregistré »", async () => {
    queueAssistantReply({
      reply: "Je vous propose cette sortie.",
      proposals: [{ productId: 1, sku: "CAB-001", name: "Câble RJ45", unit: "pièce", type: "out", quantity: 13, currentStock: 12 }],
    });
    await renderAssistant();
    await send("Sors 13 câbles");
    await screen.findByText("Je vous propose cette sortie.");

    await fireEvent.press(screen.getByRole("button", { name: "Confirmer" }));

    expect(await screen.findByText(/stock insuffisant/)).toBeOnTheScreen();
    expect(screen.queryByText("Mouvement enregistré")).not.toBeOnTheScreen();
    const posts = getRequests("POST", "/movements");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ productId: 1, type: "out", quantity: 13 });
  });
});

describe("AssistantScreen : erreurs", () => {
  it.each([
    [503, MSG_503],
    [502, MSG_502],
  ])("erreur %d : le message de l'API s'affiche dans le fil et la saisie reste utilisable", async (status, message) => {
    failOnce("post", "/assistant/chat", status, message);
    queueAssistantReply({ reply: "Me revoilà.", proposals: [] });
    await renderAssistant();

    await send("Combien de câbles ?");

    expect(await screen.findByText(message)).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText(THINKING)).not.toBeOnTheScreen());

    await fireEvent.changeText(input(), "Et maintenant ?");
    expect(sendButton()).toBeEnabled();
    await fireEvent.press(sendButton());

    expect(await screen.findByText("Me revoilà.")).toBeOnTheScreen();
  });

  it("erreur réseau : un message français générique s'affiche et la saisie reste utilisable", async () => {
    networkErrorOnce("post", "/assistant/chat");
    await renderAssistant();

    await send("Combien de câbles ?");

    expect(await screen.findByText(/injoignable|connexion|réseau/i)).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText(THINKING)).not.toBeOnTheScreen());

    await fireEvent.changeText(input(), "Nouvel essai");
    expect(sendButton()).toBeEnabled();
  });
});
