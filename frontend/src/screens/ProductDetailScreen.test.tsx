import { fireEvent, screen, waitFor } from "@testing-library/react-native";

import { getRequests } from "../mocks/data";
import { failOnce, holdGet, holdPost, renderWithClient } from "../test-utils";
import ProductDetailScreen from "./ProductDetailScreen";

jest.mock("expo-router", () => require("../mocks/expoRouter").expoRouterMock);

/** Ligne d'historique : "+N" / "-N" (tiret ASCII) en début de texte, éventuellement suivi de l'unité. */
const movementText = (signed: string) => new RegExp(`^${signed.replace("+", "\\+")}(\\s|$)`);

async function renderProduct(productId: number, waitFor = "Câble RJ45") {
  await renderWithClient(<ProductDetailScreen productId={productId} />);
  await screen.findByText(waitFor);
}

async function openForm(button: "Entrée" | "Sortie") {
  await fireEvent.press(screen.getByRole("button", { name: button }));
  const title = button === "Entrée" ? "Nouvelle entrée" : "Nouvelle sortie";
  expect(await screen.findByText(title)).toBeOnTheScreen();
}

describe("ProductDetailScreen : fiche", () => {
  it("affiche des squelettes (conteneur « Chargement ») pendant le chargement", async () => {
    const gate = holdGet("/products/1");
    await renderWithClient(<ProductDetailScreen productId={1} />);

    expect(screen.getByLabelText("Chargement")).toBeOnTheScreen();

    gate.release();
    expect(await screen.findByText("Câble RJ45")).toBeOnTheScreen();
    expect(screen.queryByLabelText("Chargement")).not.toBeOnTheScreen();
  });

  it("affiche nom, SKU, quantité actuelle et unité, sans badge si le stock est au-dessus du seuil", async () => {
    await renderProduct(1);

    expect(screen.getByText("CAB-001")).toBeOnTheScreen();
    expect(await screen.findByText("12")).toBeOnTheScreen();
    expect(screen.getAllByText("pièce").length).toBeGreaterThanOrEqual(1);
    expect(screen.queryByText("Sous le seuil")).not.toBeOnTheScreen();
  });

  it("affiche le badge « Sous le seuil » si le produit est sous son seuil", async () => {
    await renderProduct(2, "Vis inox");

    expect(screen.getByText("VIS-002")).toBeOnTheScreen();
    expect(await screen.findByText("Sous le seuil")).toBeOnTheScreen();
    expect(screen.getByText("3")).toBeOnTheScreen();
  });

  it("affiche l'historique : +N pour une entrée, -N pour une sortie, et le commentaire s'il existe", async () => {
    await renderProduct(1);

    expect(await screen.findByText(movementText("+20"))).toBeOnTheScreen();
    expect(screen.getByText(movementText("-8"))).toBeOnTheScreen();
    expect(screen.getByText("Réception fournisseur")).toBeOnTheScreen();

    const movementRequests = getRequests("GET", "/movements");
    expect(movementRequests.length).toBeGreaterThanOrEqual(1);
    expect(movementRequests.every((r) => new URLSearchParams(r.search).get("productId") === "1")).toBe(true);
  });

  it("affiche « Aucun mouvement » quand l'historique est vide", async () => {
    await renderProduct(3, "Gants de protection");

    expect(await screen.findByText("Aucun mouvement")).toBeOnTheScreen();
    expect(screen.getByText("0")).toBeOnTheScreen();
  });

  it("affiche « Produit introuvable » pour un produit inexistant (404)", async () => {
    await renderWithClient(<ProductDetailScreen productId={999} />);

    expect(await screen.findByText("Produit introuvable")).toBeOnTheScreen();
    expect(screen.queryByRole("button", { name: "Entrée" })).not.toBeOnTheScreen();
  });

  it("affiche une erreur et relance la requête avec « Réessayer »", async () => {
    failOnce("get", "/products/1");
    await renderWithClient(<ProductDetailScreen productId={1} />);

    expect(await screen.findByText("Impossible de charger les données")).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole("button", { name: "Réessayer" }));

    expect(await screen.findByText("Câble RJ45")).toBeOnTheScreen();
    expect(screen.queryByText("Impossible de charger les données")).not.toBeOnTheScreen();
  });
});

describe("ProductDetailScreen : mouvements (POST /movements)", () => {
  it("« Entrée » ouvre « Nouvelle entrée » avec Quantité, Commentaire, Valider et Annuler", async () => {
    await renderProduct(1);
    await openForm("Entrée");

    expect(screen.getByLabelText("Quantité")).toBeOnTheScreen();
    expect(screen.getByLabelText("Commentaire")).toBeOnTheScreen();
    expect(screen.getByRole("button", { name: "Valider" })).toBeOnTheScreen();
    expect(screen.getByRole("button", { name: "Annuler" })).toBeOnTheScreen();
  });

  it("« Annuler » ferme le formulaire sans rien envoyer", async () => {
    await renderProduct(1);
    await openForm("Sortie");
    await fireEvent.changeText(screen.getByLabelText("Quantité"), "2");

    await fireEvent.press(screen.getByRole("button", { name: "Annuler" }));

    await waitFor(() => expect(screen.queryByText("Nouvelle sortie")).not.toBeOnTheScreen());
    expect(getRequests("POST", "/movements")).toHaveLength(0);
  });

  it("enregistre une entrée sans commentaire, ferme le formulaire et met à jour quantité et historique", async () => {
    await renderProduct(1);
    await screen.findByText("12");
    await openForm("Entrée");

    await fireEvent.changeText(screen.getByLabelText("Quantité"), "5");
    await fireEvent.press(screen.getByRole("button", { name: "Valider" }));

    await waitFor(() => expect(screen.queryByText("Nouvelle entrée")).not.toBeOnTheScreen());
    expect(await screen.findByText("17")).toBeOnTheScreen();
    expect(await screen.findByText(movementText("+5"))).toBeOnTheScreen();

    const posts = getRequests("POST", "/movements");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ productId: 1, type: "in", quantity: 5 });
  });

  it("enregistre une sortie avec commentaire et met à jour quantité et historique", async () => {
    await renderProduct(1);
    await screen.findByText("12");
    await openForm("Sortie");

    await fireEvent.changeText(screen.getByLabelText("Quantité"), "2");
    await fireEvent.changeText(screen.getByLabelText("Commentaire"), "Commande 42");
    await fireEvent.press(screen.getByRole("button", { name: "Valider" }));

    await waitFor(() => expect(screen.queryByText("Nouvelle sortie")).not.toBeOnTheScreen());
    expect(await screen.findByText("10")).toBeOnTheScreen();
    expect(await screen.findByText(movementText("-2"))).toBeOnTheScreen();
    expect(screen.getByText("Commande 42")).toBeOnTheScreen();

    const posts = getRequests("POST", "/movements");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ productId: 1, type: "out", quantity: 2, comment: "Commande 42" });
  });

  it.each(["", "abc", "1.5", "0", "-3"])(
    "refuse la quantité %p (« Quantité invalide ») sans envoyer de requête",
    async (value) => {
      await renderProduct(1);
      await openForm("Entrée");

      await fireEvent.changeText(screen.getByLabelText("Quantité"), value);
      await fireEvent.press(screen.getByRole("button", { name: "Valider" }));

      expect(await screen.findByText("Quantité invalide")).toBeOnTheScreen();
      expect(getRequests("POST", "/movements")).toHaveLength(0);
      expect(screen.getByText("Nouvelle entrée")).toBeOnTheScreen();
    },
  );

  it("sortie supérieure au stock (409) : alerte « Stock insuffisant » avec le message de l'API, formulaire ouvert", async () => {
    await renderProduct(1);
    await screen.findByText("12");
    await openForm("Sortie");

    await fireEvent.changeText(screen.getByLabelText("Quantité"), "13");
    await fireEvent.press(screen.getByRole("button", { name: "Valider" }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(/Stock insuffisant/);
    expect(alert).toHaveTextContent(/stock insuffisant/);
    expect(screen.getByText("Nouvelle sortie")).toBeOnTheScreen();
    expect(screen.getByLabelText("Quantité")).toBeOnTheScreen();
    expect(screen.getByText("12")).toBeOnTheScreen();
    expect(getRequests("POST", "/movements")).toHaveLength(1);
  });

  it("efface l'alerte 409 dès que la quantité est modifiée", async () => {
    await renderProduct(1);
    await screen.findByText("12");
    await openForm("Sortie");

    await fireEvent.changeText(screen.getByLabelText("Quantité"), "13");
    await fireEvent.press(screen.getByRole("button", { name: "Valider" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(/Stock insuffisant/);

    await fireEvent.changeText(screen.getByLabelText("Quantité"), "5");

    await waitFor(() => expect(screen.queryByRole("alert")).not.toBeOnTheScreen());
    expect(screen.getByText("Nouvelle sortie")).toBeOnTheScreen();
  });

  it("pendant l'envoi : un second appui sur « Valider » n'envoie rien et « Annuler » ne ferme pas", async () => {
    await renderProduct(1);
    await screen.findByText("12");
    await openForm("Entrée");

    const gate = holdPost("/movements");
    await fireEvent.changeText(screen.getByLabelText("Quantité"), "3");
    await fireEvent.press(screen.getByRole("button", { name: "Valider" }));
    await fireEvent.press(screen.getByRole("button", { name: "Valider" }));
    await fireEvent.press(screen.getByRole("button", { name: "Annuler" }));

    expect(screen.getByText("Nouvelle entrée")).toBeOnTheScreen();

    gate.release();
    expect(await screen.findByText("15")).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText("Nouvelle entrée")).not.toBeOnTheScreen());
    expect(getRequests("POST", "/movements")).toHaveLength(1);
  });
});
