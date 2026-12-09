import { fireEvent, screen, waitFor } from "@testing-library/react-native";

import { getRequests } from "../mocks/data";
import { failOnce, holdGet, renderWithClient, respondWith } from "../test-utils";
import ProductsScreen from "./ProductsScreen";

jest.mock("expo-router", () => require("../mocks/expoRouter").expoRouterMock);

async function renderLoaded() {
  await renderWithClient(<ProductsScreen />);
  await screen.findByText("CAB-001");
}

async function openCreateForm() {
  await fireEvent.press(screen.getByRole("button", { name: "Nouveau produit" }));
  expect(await screen.findByLabelText("SKU")).toBeOnTheScreen();
}

describe("ProductsScreen : liste (GET /products)", () => {
  it("affiche des squelettes (conteneur « Chargement ») pendant le chargement", async () => {
    const gate = holdGet("/products");
    await renderWithClient(<ProductsScreen />);

    expect(screen.getByLabelText("Chargement")).toBeOnTheScreen();

    gate.release();
    expect(await screen.findByText("CAB-001")).toBeOnTheScreen();
    expect(screen.queryByLabelText("Chargement")).not.toBeOnTheScreen();
  });

  it("affiche le SKU et le nom de chaque produit", async () => {
    await renderLoaded();

    for (const [sku, name] of [
      ["CAB-001", "Câble RJ45"],
      ["VIS-002", "Vis inox"],
      ["GAN-003", "Gants de protection"],
      ["RUB-004", "Ruban adhésif"],
    ]) {
      expect(screen.getByText(sku)).toBeOnTheScreen();
      expect(screen.getByText(name)).toBeOnTheScreen();
      expect(screen.getByRole("button", { name: `Modifier ${sku}` })).toBeOnTheScreen();
      expect(screen.getByRole("button", { name: `Supprimer ${sku}` })).toBeOnTheScreen();
    }
  });

  it("affiche « Aucun produit » quand la liste est vide", async () => {
    respondWith("/products", []);
    await renderWithClient(<ProductsScreen />);

    expect(await screen.findByText("Aucun produit")).toBeOnTheScreen();
  });

  it("affiche une erreur et relance la requête avec « Réessayer »", async () => {
    failOnce("get", "/products");
    await renderWithClient(<ProductsScreen />);

    expect(await screen.findByText("Impossible de charger les données")).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole("button", { name: "Réessayer" }));

    expect(await screen.findByText("CAB-001")).toBeOnTheScreen();
    expect(screen.queryByText("Impossible de charger les données")).not.toBeOnTheScreen();
  });
});

describe("ProductsScreen : création (POST /products)", () => {
  it("ouvre un formulaire avec les champs SKU, Nom, Unité, Seuil d'alerte et les boutons Enregistrer / Annuler", async () => {
    await renderLoaded();
    await openCreateForm();

    expect(screen.getByLabelText("Nom")).toBeOnTheScreen();
    expect(screen.getByLabelText("Unité")).toBeOnTheScreen();
    expect(screen.getByLabelText("Seuil d'alerte")).toBeOnTheScreen();
    expect(screen.getByRole("button", { name: "Enregistrer" })).toBeOnTheScreen();
    expect(screen.getByRole("button", { name: "Annuler" })).toBeOnTheScreen();
  });

  it("« Annuler » ferme le formulaire sans rien envoyer", async () => {
    await renderLoaded();
    await openCreateForm();
    await fireEvent.changeText(screen.getByLabelText("SKU"), "PIN-005");

    await fireEvent.press(screen.getByRole("button", { name: "Annuler" }));

    await waitFor(() => expect(screen.queryByLabelText("SKU")).not.toBeOnTheScreen());
    expect(getRequests("POST", "/products")).toHaveLength(0);
  });

  it("crée le produit (minThreshold en nombre) puis l'affiche dans la liste", async () => {
    await renderLoaded();
    await openCreateForm();

    await fireEvent.changeText(screen.getByLabelText("SKU"), "PIN-005");
    await fireEvent.changeText(screen.getByLabelText("Nom"), "Pinces coupantes");
    await fireEvent.changeText(screen.getByLabelText("Unité"), "pièce");
    await fireEvent.changeText(screen.getByLabelText("Seuil d'alerte"), "4");
    await fireEvent.press(screen.getByRole("button", { name: "Enregistrer" }));

    expect(await screen.findByText("Pinces coupantes")).toBeOnTheScreen();
    expect(screen.getByText("PIN-005")).toBeOnTheScreen();

    const posts = getRequests("POST", "/products");
    expect(posts).toHaveLength(1);
    expect(posts[0].body).toEqual({ sku: "PIN-005", name: "Pinces coupantes", unit: "pièce", minThreshold: 4 });
  });

  it("affiche le message de l'API (409, SKU déjà pris) en alerte et garde le formulaire ouvert", async () => {
    await renderLoaded();
    await openCreateForm();

    await fireEvent.changeText(screen.getByLabelText("SKU"), "cab-001");
    await fireEvent.changeText(screen.getByLabelText("Nom"), "Doublon");
    await fireEvent.changeText(screen.getByLabelText("Unité"), "pièce");
    await fireEvent.changeText(screen.getByLabelText("Seuil d'alerte"), "0");
    await fireEvent.press(screen.getByRole("button", { name: "Enregistrer" }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(/SKU déjà utilisé/);
    expect(screen.getByLabelText("SKU")).toBeOnTheScreen();
    expect(screen.getByRole("button", { name: "Enregistrer" })).toBeOnTheScreen();
    expect(screen.queryByText("Doublon")).not.toBeOnTheScreen();
  });

  it("refuse les champs SKU, Nom et Unité vides (« Champ obligatoire ») sans envoyer de requête", async () => {
    await renderLoaded();
    await openCreateForm();

    await fireEvent.press(screen.getByRole("button", { name: "Enregistrer" }));

    expect(await screen.findAllByText("Champ obligatoire")).toHaveLength(3);
    expect(getRequests("POST", "/products")).toHaveLength(0);
    expect(screen.getByLabelText("SKU")).toBeOnTheScreen();
  });

  it("refuse un seul champ obligatoire vide (Nom) sans envoyer de requête", async () => {
    await renderLoaded();
    await openCreateForm();

    await fireEvent.changeText(screen.getByLabelText("SKU"), "PIN-005");
    await fireEvent.changeText(screen.getByLabelText("Unité"), "pièce");
    await fireEvent.press(screen.getByRole("button", { name: "Enregistrer" }));

    expect(await screen.findAllByText("Champ obligatoire")).toHaveLength(1);
    expect(getRequests("POST", "/products")).toHaveLength(0);
  });
});

describe("ProductsScreen : modification (PATCH /products/:id)", () => {
  it("préremplit le formulaire, rend le SKU non modifiable, envoie name/unit/minThreshold et met la liste à jour", async () => {
    await renderLoaded();

    await fireEvent.press(screen.getByRole("button", { name: "Modifier CAB-001" }));

    const skuInput = await screen.findByLabelText("SKU");
    expect(skuInput).toHaveDisplayValue("CAB-001");
    expect(skuInput.props.editable).toBe(false);
    expect(screen.getByLabelText("Nom")).toHaveDisplayValue("Câble RJ45");
    expect(screen.getByLabelText("Unité")).toHaveDisplayValue("pièce");
    expect(screen.getByLabelText("Seuil d'alerte")).toHaveDisplayValue("5");

    await fireEvent.changeText(screen.getByLabelText("Nom"), "Câble RJ45 Cat6");
    await fireEvent.changeText(screen.getByLabelText("Seuil d'alerte"), "6");
    await fireEvent.press(screen.getByRole("button", { name: "Enregistrer" }));

    expect(await screen.findByText("Câble RJ45 Cat6")).toBeOnTheScreen();

    const patches = getRequests("PATCH", "/products/1");
    expect(patches).toHaveLength(1);
    expect(patches[0].body).toEqual({ name: "Câble RJ45 Cat6", unit: "pièce", minThreshold: 6 });
    expect(patches[0].body).not.toHaveProperty("sku");
    expect(getRequests("POST", "/products")).toHaveLength(0);
  });

  it("refuse un Nom vidé (« Champ obligatoire ») sans envoyer de requête", async () => {
    await renderLoaded();
    await fireEvent.press(screen.getByRole("button", { name: "Modifier VIS-002" }));
    await screen.findByLabelText("Nom");

    await fireEvent.changeText(screen.getByLabelText("Nom"), "");
    await fireEvent.press(screen.getByRole("button", { name: "Enregistrer" }));

    expect(await screen.findByText("Champ obligatoire")).toBeOnTheScreen();
    expect(getRequests("PATCH")).toHaveLength(0);
  });
});

describe("ProductsScreen : suppression (DELETE /products/:id)", () => {
  it("demande confirmation ; « Annuler » n'envoie rien", async () => {
    await renderLoaded();

    await fireEvent.press(screen.getByRole("button", { name: "Supprimer GAN-003" }));

    expect(await screen.findByText("Supprimer le produit GAN-003 ?")).toBeOnTheScreen();
    expect(screen.getByRole("button", { name: "Confirmer" })).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole("button", { name: "Annuler" }));

    await waitFor(() => expect(screen.queryByText("Supprimer le produit GAN-003 ?")).not.toBeOnTheScreen());
    expect(getRequests("DELETE")).toHaveLength(0);
    expect(screen.getByText("GAN-003")).toBeOnTheScreen();
  });

  it("« Confirmer » supprime le produit, qui disparaît de la liste", async () => {
    await renderLoaded();

    await fireEvent.press(screen.getByRole("button", { name: "Supprimer GAN-003" }));
    await fireEvent.press(await screen.findByRole("button", { name: "Confirmer" }));

    await waitFor(() => expect(screen.queryByText("Gants de protection")).not.toBeOnTheScreen());
    expect(screen.queryByText("GAN-003")).not.toBeOnTheScreen();
    expect(getRequests("DELETE", "/products/3")).toHaveLength(1);
    expect(screen.getByText("CAB-001")).toBeOnTheScreen();
  });

  it("affiche le message de l'API en alerte (409, produit avec mouvements) et garde le produit", async () => {
    await renderLoaded();

    await fireEvent.press(screen.getByRole("button", { name: "Supprimer CAB-001" }));
    expect(await screen.findByText("Supprimer le produit CAB-001 ?")).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole("button", { name: "Confirmer" }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(/le produit a des mouvements de stock/);
    expect(getRequests("DELETE", "/products/1")).toHaveLength(1);
    expect(screen.getByText("Câble RJ45")).toBeOnTheScreen();
  });
});
